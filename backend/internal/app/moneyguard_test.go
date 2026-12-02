package app_test

import (
	"strings"
	"testing"

	"btn-ops/internal/app/apptest"
	"btn-ops/internal/auth"
)

// Site roles never see an amount: money-only endpoints answer 403 and amounts are removed from every response,
// while managers keep them.
func TestSiteRolesSeeNoMoney(t *testing.T) {
	e := apptest.New(t)
	sup := e.User(auth.RoleSupervisor)
	gm := e.User(auth.RoleGeneralManager)
	q := "?from=2026-11-01&to=2026-11-30"

	for _, p := range []string{"/api/sales/receivables", "/api/sales/delivery-charges", "/api/procurement/reports/spend" + q} {
		if r := e.Do("GET", p, nil, sup); r.StatusCode != 403 {
			t.Fatalf("supervisor %s: %d", p, r.StatusCode)
		}
	}

	var d struct {
		Kpis  []struct{ Key, Unit string }
		Sales *struct{ Revenue *float64 } `json:"sales"`
	}
	e.Decode(e.Do("GET", "/api/dashboard"+q, nil, sup), &d)
	for _, k := range d.Kpis {
		if k.Unit == "rwf" {
			t.Fatalf("supervisor money KPI %s", k.Key)
		}
	}
	if d.Sales != nil && d.Sales.Revenue != nil {
		t.Fatal("supervisor sees revenue")
	}
	var me struct{ User struct{ Permissions []string } }
	e.Decode(e.Do("GET", "/api/auth/me", nil, sup), &me)
	if strings.Contains(strings.Join(me.User.Permissions, ","), "money.view") {
		t.Fatal("supervisor holds money.view")
	}

	// managers keep money
	var g struct{ Kpis []struct{ Key, Unit string } }
	e.Decode(e.Do("GET", "/api/dashboard"+q, nil, gm), &g)
	found := false
	for _, k := range g.Kpis {
		found = found || k.Unit == "rwf"
	}
	if !found {
		t.Fatal("GM lost the money KPIs")
	}
	if r := e.Do("GET", "/api/sales/receivables", nil, gm); r.StatusCode != 200 {
		t.Fatalf("GM receivables: %d", r.StatusCode)
	}
}
