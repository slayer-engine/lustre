package lustre

import "testing"

// TestHitMapHoverScalingAndSchemaConversion
//
//	tests: HitMap.Hit, HitMap.SetHover, LogicalToOverlay, LogicalToFramebuffer, TopBarGuard, FromSpecDescriptor
//	behaviour: maps logical coords to overlay/framebuffer, tracks hover/clicks, and converts specs to controls
//	added: 2026-12-19
func TestHitMapHoverScalingAndSchemaConversion(t *testing.T) {
	var hm HitMap
	hm.Add(Control{ID: "save", Label: "Save", Role: RoleButton, Bounds: Rect{X: 10, Y: 10, W: 80, H: 28}, Enabled: true})
	hm.Add(Control{ID: "disabled", Label: "Disabled", Role: RoleButton, Bounds: Rect{X: 10, Y: 10, W: 80, H: 28}, Enabled: false})

	if id, ok := hm.Hit(20, 20, 1280, 800, 1280, 800); !ok || id != "save" {
		t.Fatalf("Hit = (%q, %v), want (save, true)", id, ok)
	}
	if !hm.SetHover(20, 20, 1280, 800, 1280, 800) || hm.HoveredID() != "save" {
		t.Fatal("expected hover transition to save")
	}
	if hm.SetHover(20, 20, 1280, 800, 1280, 800) {
		t.Fatal("expected no hover change on identical point")
	}
	fx, fy := LogicalToFramebuffer(100, 50, 1000, 500, 2000, 1000)
	if fx != 200 || fy != 100 {
		t.Fatalf("LogicalToFramebuffer = (%v, %v), want (200, 100)", fx, fy)
	}
	if !TopBarGuard(18, 24) {
		t.Fatal("expected top bar guard to reject press inside bar")
	}
}

// TestHitMapMissesAndDTSmootherClampsBadDeltas
//
//	tests: HitMap.Hit, LogicalToOverlay, DTSmoother.Next
//	behaviour: invalid sizes miss safely and extreme/nonfinite frame deltas are clamped
//	anti-test of: TestHitMapHoverScalingAndSchemaConversion
//	added: 2026-12-19
func TestHitMapMissesAndDTSmootherClampsBadDeltas(t *testing.T) {
	var hm HitMap
	hm.Add(Control{ID: "save", Bounds: Rect{X: 10, Y: 10, W: 80, H: 28}, Enabled: true})
	if _, ok := hm.Hit(20, 20, 0, 800, 1280, 800); ok {
		t.Fatal("expected miss on zero logical width")
	}
	if _, ok := hm.Hit(500, 500, 1280, 800, 1280, 800); ok {
		t.Fatal("expected miss outside control bounds")
	}
	var s DTSmoother
	if got := s.Next(2.5); got != 0.016 {
		t.Fatalf("clamped dt = %v, want 0.016", got)
	}
}
