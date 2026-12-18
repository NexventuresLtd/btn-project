package production

import (
	"reflect"
	"testing"
)

// PRD-05: lockTargets hands each line the target its entry already carries, matched by product + batch first and by
// product alone when the batch was renamed; a line with no counterpart gets none.
func TestLockTargets(t *testing.T) {
	existing := []lineRec{
		{ProductID: "p1", BatchRef: "DAY-1", LineQty: LineQty{TargetQty: 1500}},
		{ProductID: "p1", BatchRef: "B2", LineQty: LineQty{TargetQty: 300}},
		{ProductID: "p2", BatchRef: "DAY-1", LineQty: LineQty{TargetQty: 800}},
	}
	in := func(product, batch string, target int) inputLine {
		return inputLine{ProductID: product, BatchRef: batch, LineQty: LineQty{TargetQty: target, ProducedQty: 10}}
	}
	got := []inputLine{
		in("p1", " b2 ", 9999),    // same batch, any case or spacing → 300
		in("p1", "DAY-1", 9999),   // same batch → 1500
		in("p2", "RENAMED", 9999), // batch renamed → falls back to the product's target, 800
		in("p3", "DAY-1", 9999),   // new product → none
		in("p1", "EXTRA", 9999),   // every p1 target already handed out → none
	}
	lockTargets(got, existing)
	want := []int{300, 1500, 800, 0, 0}
	for i, l := range got {
		if l.TargetQty != want[i] {
			t.Errorf("line %d: target %d, want %d", i, l.TargetQty, want[i])
		}
	}

	// a new entry has nothing to keep: whatever was typed is dropped
	fresh := []inputLine{in("p1", "", 1500)}
	lockTargets(fresh, nil)
	if fresh[0].TargetQty != 0 {
		t.Errorf("new entry kept a typed target: %d", fresh[0].TargetQty)
	}

	// an exact batch match is not stolen by an earlier line that only matches by product
	steal := []inputLine{in("p1", "RENAMED", 0), in("p1", "B2", 0)}
	lockTargets(steal, existing[:2])
	if got := []int{steal[0].TargetQty, steal[1].TargetQty}; !reflect.DeepEqual(got, []int{1500, 300}) {
		t.Errorf("exact match stolen: %v", got)
	}
}
