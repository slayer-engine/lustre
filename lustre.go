// Package lustre provides shared presentation, hit-testing, scaling, and
// schema-driven control primitives for GoGPU Slayer-engine front-ends.
// It has zero GPU or scene dependencies at the root package level.
package lustre

import "math"

// Rect is an integer axis-aligned rectangle in overlay/layout coordinates.
type Rect struct {
	X, Y, W, H int
}

// Contains reports whether integer point (px, py) lies inside r.
func (r Rect) Contains(px, py int) bool {
	return px >= r.X && px < r.X+r.W && py >= r.Y && py < r.Y+r.H
}

// Role identifies the semantic widget role for layout and future accessibility.
type Role uint8

const (
	RoleButton Role = iota + 1
	RoleTab
	RoleStepper
	RoleToggle
	RoleChoice
	RoleListItem
	RoleLabel
)

// Control describes one rendered element in a shared pane or menu bar.
// Label, Role, and ValueText carry accessibility metadata from day one.
type Control struct {
	ID        string
	Label     string
	Role      Role
	ValueText string
	Bounds    Rect
	Active    bool
	Hovered   bool
	Enabled   bool
}

// HitMap tracks clickable controls and hover transitions without mutating
// application state.
type HitMap struct {
	controls []Control
	hoverX   int
	hoverY   int
	hoverID  string
}

// Reset clears the current frame's registered controls.
func (m *HitMap) Reset() {
	m.controls = m.controls[:0]
}

// Add registers a control for hit-testing and hover tracking.
func (m *HitMap) Add(c Control) {
	m.controls = append(m.controls, c)
}

// Controls returns the controls registered for the current frame.
func (m *HitMap) Controls() []Control {
	return m.controls
}

// Hit maps logical window coordinates into overlay space and returns the ID
// of the topmost enabled control under the pointer.
func (m *HitMap) Hit(
	px, py float64,
	logicalW, logicalH, overlayW, overlayH int,
) (string, bool) {
	ox, oy, ok := LogicalToOverlay(
		px, py, logicalW, logicalH, overlayW, overlayH)
	if !ok {
		return "", false
	}
	for i := len(m.controls) - 1; i >= 0; i-- {
		c := m.controls[i]
		if c.Enabled && c.Bounds.Contains(ox, oy) {
			return c.ID, true
		}
	}
	return "", false
}

// SetHover updates the pointer location in overlay space and reports whether
// the hovered control ID changed.
func (m *HitMap) SetHover(
	px, py float64,
	logicalW, logicalH, overlayW, overlayH int,
) bool {
	ox, oy, ok := LogicalToOverlay(
		px, py, logicalW, logicalH, overlayW, overlayH)
	if !ok {
		ox, oy = -1, -1
	}
	m.hoverX, m.hoverY = ox, oy
	next := ""
	for i := len(m.controls) - 1; i >= 0; i-- {
		c := m.controls[i]
		if c.Enabled && c.Bounds.Contains(ox, oy) {
			next = c.ID
			break
		}
	}
	changed := next != m.hoverID
	m.hoverID = next
	return changed
}

// HoveredID returns the ID of the currently hovered control, or "".
func (m *HitMap) HoveredID() string { return m.hoverID }

// LogicalToOverlay converts logical window DIP coordinates into integer
// overlay texture coordinates, avoiding IEEE-754 floor truncation at exact
// integer boundaries (e.g. 53/760*760 = 52.999... -> 53).
func LogicalToOverlay(
	px, py float64,
	logicalW, logicalH, overlayW, overlayH int,
) (int, int, bool) {
	if logicalW < 1 || logicalH < 1 || overlayW < 1 || overlayH < 1 {
		return 0, 0, false
	}
	ox := int(math.Floor(
		(px*float64(overlayW))/float64(logicalW) + 1e-9))
	oy := int(math.Floor(
		(py*float64(overlayH))/float64(logicalH) + 1e-9))
	return ox, oy, true
}

// LogicalToFramebuffer converts logical window DIP coordinates into physical
// framebuffer pixels.
func LogicalToFramebuffer(
	x, y float32,
	logicalW, logicalH, fbW, fbH int,
) (float32, float32) {
	if logicalW < 1 || logicalH < 1 {
		return x, y
	}
	return x * float32(fbW) / float32(logicalW),
		y * float32(fbH) / float32(logicalH)
}

// TopBarGuard reports whether a pointer press lies in the window's top bar
// margin where drags should not start camera orbit or scrubbing.
func TopBarGuard(y float64, barHeight float64) bool {
	return y <= barHeight
}

// DTSmoother clamps and exponentially smooths frame deltas to avoid animation
// jumps during macOS modal window-move loops.
type DTSmoother struct {
	// MaxDT defaults to 0.05s when <= 0.
	MaxDT float64
	// Alpha is the blend weight for a new sample; it defaults to 0.20
	// when <= 0.
	Alpha  float64
	smooth float64
}

// Next accepts a raw delta in seconds and returns the smoothed delta.
func (s *DTSmoother) Next(rawDT float64) float64 {
	maxDT := s.MaxDT
	if maxDT <= 0 {
		maxDT = 0.05
	}
	alpha := s.Alpha
	if alpha <= 0 || alpha > 1 {
		alpha = 0.20
	}
	if rawDT < 0 || rawDT > maxDT ||
		math.IsNaN(rawDT) || math.IsInf(rawDT, 0) {
		rawDT = 0.016
	}
	if s.smooth <= 0 {
		s.smooth = rawDT
	} else {
		s.smooth = s.smooth*(1-alpha) + rawDT*alpha
	}
	return s.smooth
}
