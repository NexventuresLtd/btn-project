package production_test

import (
	"context"
	"testing"

	"btn-ops/internal/auth"
)

// PRD-05: the production manager sets a line's target; a supervisor's figure is ignored, and a supervisor's edit
// keeps the target the manager set.
func TestOnlyProductionManagerSetsLineTargets(t *testing.T) {
	f := setup(t)
	e := f.e
	sup := e.User(auth.RoleSupervisor)
	pm := e.User(auth.RoleProductionManager)
	d := day(-1)

	target := func(reportID string) int {
		t.Helper()
		var n int
		if err := e.Pool.QueryRow(context.Background(), `SELECT COALESCE(SUM("targetQty"), 0)::int FROM "ProductionLine" WHERE "reportId"=$1`, reportID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	withTarget := func(n int, produced int) map[string]any {
		return f.entry(f.plant1, d, "DAY", false, line(f.hb20, produced, map[string]any{"targetQty": n}))
	}

	// the supervisor types a target on a new entry: it is not kept
	var a entry
	r := e.Do("POST", "/api/production/reports", withTarget(1500, 1200), sup)
	e.Decode(r, &a)
	if r.StatusCode != 201 || target(a.ID) != 0 {
		t.Fatalf("supervisor create: %d, target %d", r.StatusCode, target(a.ID))
	}

	// the production manager sets it on the same entry
	if r := e.Do("PATCH", "/api/production/reports/"+a.ID, withTarget(1500, 1200), pm); r.StatusCode != 200 || target(a.ID) != 1500 {
		t.Fatalf("manager sets target: %d, target %d, %s", r.StatusCode, target(a.ID), e.Text(r))
	}

	// the supervisor edits the figures and tries a different target: the manager's target stays
	if r := e.Do("PATCH", "/api/production/reports/"+a.ID, withTarget(9999, 1300), sup); r.StatusCode != 200 || target(a.ID) != 1500 {
		t.Fatalf("supervisor edit: %d, target %d, %s", r.StatusCode, target(a.ID), e.Text(r))
	}
	// ...and sending no target at all keeps it too
	if r := e.Do("PATCH", "/api/production/reports/"+a.ID, f.entry(f.plant1, d, "DAY", false, line(f.hb20, 1250, nil)), sup); r.StatusCode != 200 || target(a.ID) != 1500 {
		t.Fatalf("supervisor edit without target: %d, target %d", r.StatusCode, target(a.ID))
	}
	var produced int
	if err := e.Pool.QueryRow(context.Background(), `SELECT "producedQty" FROM "ProductionLine" WHERE "reportId"=$1`, a.ID).Scan(&produced); err != nil || produced != 1250 {
		t.Fatalf("supervisor's own figures are saved: %d %v", produced, err)
	}

	// a manager creating an entry sets the target straight away
	var b entry
	r = e.Do("POST", "/api/production/reports", f.entry(f.plant1, day(-2), "NIGHT", false, line(f.hb20, 900, map[string]any{"targetQty": 1000})), pm)
	e.Decode(r, &b)
	if r.StatusCode != 201 || target(b.ID) != 1000 {
		t.Fatalf("manager create: %d, target %d", r.StatusCode, target(b.ID))
	}
}
