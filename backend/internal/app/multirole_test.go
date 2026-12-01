package app_test

import (
	"slices"
	"testing"

	"btn-ops/internal/app/apptest"
	"btn-ops/internal/auth"
)

// One person, several roles: the user holds the union of the roles' permissions everywhere (/me, route guards,
// dashboards), and the Users administration stores and validates the extra roles.
func TestMultipleRoles(t *testing.T) {
	e := apptest.New(t)
	admin := e.User(auth.RoleSystemAdmin)
	super := e.User(auth.RoleSuperAdmin)

	// create a person who is Finance, Sales and Production manager
	var created struct {
		User struct {
			ID         string
			Role       string
			ExtraRoles []string `json:"extraRoles"`
		}
	}
	r := e.Do("POST", "/api/users", map[string]any{"email": "multi@btn.test", "name": "Multi Role", "role": "FINANCE_MANAGER",
		"extraRoles": []string{"SALES_MANAGER", "PRODUCTION_MANAGER", "FINANCE_MANAGER"}}, admin)
	if r.StatusCode != 201 {
		t.Fatalf("create: %d %s", r.StatusCode, e.Text(r))
	}
	e.Decode(r, &created)
	if created.User.Role != "FINANCE_MANAGER" || !slices.Equal(created.User.ExtraRoles, []string{"SALES_MANAGER", "PRODUCTION_MANAGER"}) {
		t.Fatalf("created: %+v", created.User)
	}

	// refused combinations
	for _, body := range []map[string]any{
		{"email": "x1@btn.test", "name": "X One", "role": "FINANCE_MANAGER", "extraRoles": []string{"SUPER_ADMIN"}},
		{"email": "x2@btn.test", "name": "X Two", "role": "FINANCE_MANAGER", "extraRoles": []string{"NOT_A_ROLE"}},
		{"email": "x3@btn.test", "name": "X Three", "role": "SUPERVISOR", "extraRoles": []string{"FINANCE_MANAGER"}},
	} {
		if r := e.Do("POST", "/api/users", body, super); r.StatusCode != 400 {
			t.Fatalf("combination %v accepted: %d", body["extraRoles"], r.StatusCode)
		}
	}

	// a Finance Manager who is also General Manager reads the user list (users.view comes from the GM role)
	fm := e.User(auth.RoleFinanceManager)
	if r := e.Do("GET", "/api/users", nil, fm); r.StatusCode != 403 {
		t.Fatalf("finance alone reads users: %d", r.StatusCode)
	}
	if r := e.Do("PATCH", "/api/users/"+fm.ID, map[string]any{"extraRoles": []string{"GENERAL_MANAGER"}}, admin); r.StatusCode != 200 {
		t.Fatalf("add extra role: %d %s", r.StatusCode, e.Text(r))
	}
	// the change revokes the person's sessions: sign in again
	fm = e.Relogin(fm)
	if r := e.Do("GET", "/api/users", nil, fm); r.StatusCode != 200 {
		t.Fatalf("finance + GM reads users: %d", r.StatusCode)
	}
	var me struct {
		User struct {
			Role        string
			Roles       []string
			Permissions []string
		}
	}
	e.Decode(e.Do("GET", "/api/auth/me", nil, fm), &me)
	want := auth.Roles{auth.RoleFinanceManager, auth.RoleGeneralManager}
	if me.User.Role != "FINANCE_MANAGER" || !slices.Equal(me.User.Roles, want.Strings()) || !slices.Equal(me.User.Permissions, want.Permissions()) {
		t.Fatalf("me: %+v", me.User)
	}

	// dashboards: home board of the main role, plus the boards of the extra role
	var boards struct {
		Default string
		Boards  []struct{ Key string }
	}
	e.Decode(e.Do("GET", "/api/dashboard/boards", nil, fm), &boards)
	if boards.Default != "finance" || !slices.ContainsFunc(boards.Boards, func(b struct{ Key string }) bool { return b.Key == "executive" }) {
		t.Fatalf("boards: %+v", boards)
	}

	// removing the extra role takes the permission away again
	if r := e.Do("PATCH", "/api/users/"+fm.ID, map[string]any{"extraRoles": []string{}}, admin); r.StatusCode != 200 {
		t.Fatalf("clear extra roles: %d", r.StatusCode)
	}
	fm = e.Relogin(fm)
	if r := e.Do("GET", "/api/users", nil, fm); r.StatusCode != 403 {
		t.Fatalf("after removal: %d", r.StatusCode)
	}
}
