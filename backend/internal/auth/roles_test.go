package auth

import (
	"slices"
	"testing"
)

func TestRolesUnion(t *testing.T) {
	rs := RolesOf(RoleFinanceManager, "SALES_MANAGER", "PRODUCTION_MANAGER", "FINANCE_MANAGER", "NOPE", "SALES_MANAGER")
	if !slices.Equal(rs, Roles{RoleFinanceManager, RoleSalesManager, RoleProductionManager}) {
		t.Fatalf("RolesOf dedupe/order: %v", rs)
	}
	if rs.Main() != RoleFinanceManager || !slices.Equal(rs.Extra(), Roles{RoleSalesManager, RoleProductionManager}) {
		t.Fatalf("main/extra: %v %v", rs.Main(), rs.Extra())
	}
	// the union of the three roles' permissions, nothing more
	for _, p := range []Permission{"expenses.record", "sales.create", "production.record"} {
		if !rs.Can(p) {
			t.Errorf("union misses %s", p)
		}
	}
	if rs.Can("users.manage") || rs.IsSuperAdmin() {
		t.Error("union grants a permission none of the roles hold")
	}
	perms := rs.Permissions()
	for _, m := range Matrix {
		want := Can(RoleFinanceManager, m.P) || Can(RoleSalesManager, m.P) || Can(RoleProductionManager, m.P)
		if slices.Contains(perms, string(m.P)) != want {
			t.Errorf("Permissions(): %s got %v want %v", m.P, !want, want)
		}
	}
}

func TestRolesPlantScope(t *testing.T) {
	if !(Roles{RoleSupervisor, RoleStockOfficer}).PlantScoped("p1") {
		t.Error("supervisor + site stock officer must stay pinned")
	}
	if (Roles{RoleFinanceManager, RoleStockOfficer}).PlantScoped("") {
		t.Error("HQ roles are not pinned")
	}
	if (Roles{}).PlantScoped("p1") {
		t.Error("empty set pinned")
	}
}

func TestCheckCombination(t *testing.T) {
	cases := []struct {
		rs   Roles
		want string
	}{
		{Roles{RoleFinanceManager}, ""},
		{Roles{RoleFinanceManager, RoleSalesManager, RoleProductionManager}, ""},
		{Roles{RoleSupervisor, RoleStockOfficer}, ""},
		{Roles{RoleSupervisor, RoleLeadOperator}, ""},
		{Roles{RoleSuperAdmin, RoleFinanceManager}, ComboSuperAlone},
		{Roles{RoleFinanceManager, RoleSuperAdmin}, ComboSuperAlone},
		{Roles{RoleSupervisor, RoleFinanceManager}, ComboSiteMix},
		{Roles{RoleGeneralManager, RoleOperator}, ComboSiteMix},
	}
	for _, c := range cases {
		if got := CheckCombination(c.rs); got != c.want {
			t.Errorf("%v: got %q want %q", c.rs, got, c.want)
		}
	}
}

func TestUserAll(t *testing.T) {
	u := &User{Role: RoleFinanceManager}
	if !slices.Equal(u.All(), Roles{RoleFinanceManager}) {
		t.Fatalf("bare user: %v", u.All())
	}
	u.Roles = Roles{RoleFinanceManager, RoleSalesManager}
	if !u.Can("sales.create") || !u.Has(RoleSalesManager) {
		t.Fatal("extra role not applied")
	}
	// a preview swaps Role: a stale Roles must not leak the real roles
	u.Role = RoleOperator
	if !slices.Equal(u.All(), Roles{RoleOperator}) {
		t.Fatalf("swapped role: %v", u.All())
	}
	if (&User{Role: RoleFinanceManager}).Can("sales.create") {
		t.Fatal("single role gained sales.create")
	}
}
