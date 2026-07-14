package model

import "testing"

// TestComponentBIPPlanConstant pins the additive ComponentBIPPlan constant
// (design Rev 2 D6). It lives in a dedicated trailing const block with a
// sentinel comment to localize rebase collisions (A-005/B-009), NOT appended
// to the existing ComponentID block.
func TestComponentBIPPlanConstant(t *testing.T) {
	if got, want := string(ComponentBIPPlan), "bip-plan"; got != want {
		t.Fatalf("ComponentBIPPlan = %q, want %q", got, want)
	}
}
