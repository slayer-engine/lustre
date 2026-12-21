// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1
package overlay

import (
	"image"
	"image/color"
	"math"
	"testing"

	"golang.org/x/image/font/basicfont"
)

const (
	// testWidth is the width of the small overlay used by every test.
	testWidth = 32
	// testHeight is the height of the small overlay used by every test.
	testHeight = 16
	// glyphAdvance is the advance of every Face7x13 glyph in pixels.
	glyphAdvance = 7
	// ascentRows is the Face7x13 ascent in pixel rows.
	ascentRows = 11
	// descentRows is the Face7x13 descent in pixel rows.
	descentRows = 2
	// marginSlack is how many pixels two margins may differ by.
	marginSlack = 2
	// sdfEpsilon is the tolerance for signed distance comparisons.
	sdfEpsilon = 1e-9
	// halfAlpha is an alpha near one half.
	halfAlpha = 128
	// highAlpha is an alpha near three quarters.
	highAlpha = 200
	// hairlineAlpha is the alpha DrawDivider writes.
	hairlineAlpha = 18
)

var (
	// opaqueRed is a fully opaque red used as a fill.
	opaqueRed = color.NRGBA{R: 200, A: 255}
	// opaqueGreen is a fully opaque green used as a border.
	opaqueGreen = color.NRGBA{G: 255, A: 255}
	// opaqueWhite is a fully opaque white used for text.
	opaqueWhite = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	// clearColour is a fully transparent colour.
	clearColour = color.NRGBA{}
)

// newTestOverlay builds a CPU-only overlay of the given size.
func newTestOverlay(width, height int) *Overlay {
	return &Overlay{
		Width:  width,
		Height: height,
		Img:    image.NewRGBA(image.Rect(0, 0, width, height)),
	}
}

// inkBox is the bounding box and count of pixels with nonzero alpha.
type inkBox struct {
	minX, minY, maxX, maxY, count int
}

// inkOf returns the box and count of every inked pixel in o.
func inkOf(o *Overlay) inkBox {
	box := inkBox{minX: o.Width, minY: o.Height, maxX: -1, maxY: -1}
	for y := range o.Height {
		for x := range o.Width {
			if o.Img.RGBAAt(x, y).A == 0 {
				continue
			}
			box.count++
			box.minX, box.maxX = min(box.minX, x), max(box.maxX, x)
			box.minY, box.maxY = min(box.minY, y), max(box.maxY, y)
		}
	}
	return box
}

// TestBlendPixelFullAlphaWritesColour
//
//	tests: Overlay.BlendPixel
//	behaviour: a fully opaque blend overwrites the pixel with the colour
//	ft:id=lustre.overlay.blend_full_alpha
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelFullAlphaWritesColour(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.Img.SetRGBA(3, 4, color.RGBA{R: 90, G: 90, B: 90, A: 255})
	o.BlendPixel(3, 4, 10, 20, 30, 255)
	want := color.RGBA{R: 10, G: 20, B: 30, A: 255}
	if got := o.Img.RGBAAt(3, 4); got != want {
		t.Fatalf("pixel = %+v, want %+v", got, want)
	}
}

// TestBlendPixelZeroAlphaLeavesPixel
//
//	tests: Overlay.BlendPixel
//	behaviour: a blend with zero alpha leaves the pixel as it was
//	anti-test of: TestBlendPixelFullAlphaWritesColour
//	ft:id=lustre.overlay.blend_zero_alpha
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelZeroAlphaLeavesPixel(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	was := color.RGBA{R: 90, G: 90, B: 90, A: 255}
	o.Img.SetRGBA(3, 4, was)
	o.BlendPixel(3, 4, 10, 20, 30, 0)
	if got := o.Img.RGBAAt(3, 4); got != was {
		t.Fatalf("pixel = %+v, want unchanged %+v", got, was)
	}
}

// TestBlendPixelHalfAlphaLandsBetween
//
//	tests: Overlay.BlendPixel
//	behaviour: half alpha white over opaque black gives mid grey
//	ft:id=lustre.overlay.blend_half_alpha
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelHalfAlphaLandsBetween(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.Img.SetRGBA(1, 1, color.RGBA{A: 255})
	o.BlendPixel(1, 1, 255, 255, 255, halfAlpha)
	got := o.Img.RGBAAt(1, 1)
	if got.R < 126 || got.R > 130 || got.G != got.R || got.B != got.R {
		t.Fatalf("pixel = %+v, want grey near 128", got)
	}
	if got.A != 255 {
		t.Fatalf("alpha = %d, want 255 over an opaque pixel", got.A)
	}
}

// TestBlendPixelHigherAlphaIsBrighter
//
//	tests: Overlay.BlendPixel
//	behaviour: a higher source alpha moves white over black closer to white
//	anti-test of: TestBlendPixelHalfAlphaLandsBetween
//	ft:id=lustre.overlay.blend_higher_alpha
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelHigherAlphaIsBrighter(t *testing.T) {
	half := newTestOverlay(testWidth, testHeight)
	high := newTestOverlay(testWidth, testHeight)
	half.Img.SetRGBA(1, 1, color.RGBA{A: 255})
	high.Img.SetRGBA(1, 1, color.RGBA{A: 255})
	half.BlendPixel(1, 1, 255, 255, 255, halfAlpha)
	high.BlendPixel(1, 1, 255, 255, 255, highAlpha)
	if high.Img.RGBAAt(1, 1).R <= half.Img.RGBAAt(1, 1).R {
		t.Fatalf("alpha %d gave %d, alpha %d gave %d: want brighter",
			highAlpha, high.Img.RGBAAt(1, 1).R,
			halfAlpha, half.Img.RGBAAt(1, 1).R)
	}
}

// TestBlendPixelOutsideImageIsIgnored
//
//	tests: Overlay.BlendPixel
//	behaviour: blends outside the image are dropped and write nowhere
//	ft:id=lustre.overlay.blend_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelOutsideImageIsIgnored(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.BlendPixel(-1, 0, 255, 255, 255, 255)
	o.BlendPixel(0, -1, 255, 255, 255, 255)
	o.BlendPixel(testWidth, 0, 255, 255, 255, 255)
	o.BlendPixel(0, testHeight, 255, 255, 255, 255)
	if box := inkOf(o); box.count != 0 {
		t.Fatalf("%d pixels inked by outside blends, want 0", box.count)
	}
}

// TestBlendPixelLastInsidePixelsAreWritten
//
//	tests: Overlay.BlendPixel
//	behaviour: the first and last pixels of the image take a blend
//	anti-test of: TestBlendPixelOutsideImageIsIgnored
//	ft:id=lustre.overlay.blend_edges_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestBlendPixelLastInsidePixelsAreWritten(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.BlendPixel(0, 0, 255, 255, 255, 255)
	o.BlendPixel(testWidth-1, testHeight-1, 255, 255, 255, 255)
	if box := inkOf(o); box.count != 2 {
		t.Fatalf("%d pixels inked, want 2", box.count)
	}
	if o.Img.RGBAAt(testWidth-1, testHeight-1).A != 255 {
		t.Fatal("last pixel was not written")
	}
}

// TestRoundRectSDFNegativeInside
//
//	tests: roundRectSDF
//	behaviour: the signed distance at the centre of a rectangle is negative
//	ft:id=lustre.overlay.sdf_inside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFNegativeInside(t *testing.T) {
	// Centre (16, 8), half extents 10 by 6, radius 4: -6 at the centre.
	got := roundRectSDF(16, 8, 16, 8, 10, 6, 4)
	if math.Abs(got-(-6)) > sdfEpsilon {
		t.Fatalf("sdf = %v, want -6", got)
	}
}

// TestRoundRectSDFPositiveOutside
//
//	tests: roundRectSDF
//	behaviour: the signed distance well outside a rectangle is positive
//	anti-test of: TestRoundRectSDFNegativeInside
//	ft:id=lustre.overlay.sdf_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFPositiveOutside(t *testing.T) {
	// 14 pixels beyond the right edge at x = 26 is 14 from the shape.
	got := roundRectSDF(40, 8, 16, 8, 10, 6, 4)
	if math.Abs(got-14) > sdfEpsilon {
		t.Fatalf("sdf = %v, want 14", got)
	}
}

// TestRoundRectSDFZeroOnStraightEdge
//
//	tests: roundRectSDF
//	behaviour: the signed distance on the middle of a straight edge is zero
//	ft:id=lustre.overlay.sdf_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFZeroOnStraightEdge(t *testing.T) {
	right := roundRectSDF(26, 8, 16, 8, 10, 6, 4)
	top := roundRectSDF(16, 2, 16, 8, 10, 6, 4)
	if math.Abs(right) > sdfEpsilon || math.Abs(top) > sdfEpsilon {
		t.Fatalf("edge sdf right=%v top=%v, want 0", right, top)
	}
}

// TestRoundRectSDFGrowsAwayFromEdge
//
//	tests: roundRectSDF
//	behaviour: one pixel in from the edge is minus one and one out is plus one
//	anti-test of: TestRoundRectSDFZeroOnStraightEdge
//	ft:id=lustre.overlay.sdf_off_edge
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFGrowsAwayFromEdge(t *testing.T) {
	in := roundRectSDF(25, 8, 16, 8, 10, 6, 4)
	out := roundRectSDF(27, 8, 16, 8, 10, 6, 4)
	if math.Abs(in-(-1)) > sdfEpsilon || math.Abs(out-1) > sdfEpsilon {
		t.Fatalf("sdf in=%v out=%v, want -1 and 1", in, out)
	}
}

// TestRoundRectSDFCornerOfPlainRectIsOutsideRounded
//
//	tests: roundRectSDF
//	behaviour: a point inside the plain rectangle corner is outside a rounded one
//	ft:id=lustre.overlay.sdf_rounded_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFCornerOfPlainRectIsOutsideRounded(t *testing.T) {
	if got := roundRectSDF(25.5, 13.5, 16, 8, 10, 6, 4); got <= 0 {
		t.Fatalf("rounded sdf = %v, want positive", got)
	}
}

// TestRoundRectSDFCornerOfPlainRectIsInsideSquare
//
//	tests: roundRectSDF
//	behaviour: the same corner point is inside when the radius is zero
//	anti-test of: TestRoundRectSDFCornerOfPlainRectIsOutsideRounded
//	ft:id=lustre.overlay.sdf_square_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestRoundRectSDFCornerOfPlainRectIsInsideSquare(t *testing.T) {
	if got := roundRectSDF(25.5, 13.5, 16, 8, 10, 6, 0); got >= 0 {
		t.Fatalf("square sdf = %v, want negative", got)
	}
}

// TestDrawRoundRectFillsCentreOnly
//
//	tests: Overlay.DrawRoundRect
//	behaviour: the centre takes the fill and pixels far outside stay empty
//	ft:id=lustre.overlay.roundrect_fill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectFillsCentreOnly(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 4, opaqueRed, clearColour)
	want := color.RGBA{R: 200, A: 255}
	if got := o.Img.RGBAAt(16, 8); got != want {
		t.Fatalf("centre = %+v, want %+v", got, want)
	}
	for _, point := range []image.Point{{0, 0}, {31, 15}, {30, 8}, {16, 15}} {
		if got := o.Img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("pixel %v = %+v, want untouched", point, got)
		}
	}
}

// TestDrawRoundRectTransparentFillLeavesCentre
//
//	tests: Overlay.DrawRoundRect
//	behaviour: a transparent fill and border draw nothing at the centre
//	anti-test of: TestDrawRoundRectFillsCentreOnly
//	ft:id=lustre.overlay.roundrect_no_fill
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectTransparentFillLeavesCentre(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 4, clearColour, clearColour)
	if box := inkOf(o); box.count != 0 {
		t.Fatalf("%d pixels inked, want 0", box.count)
	}
}

// TestDrawRoundRectCornerIsNotFilled
//
//	tests: Overlay.DrawRoundRect
//	behaviour: the outermost corner pixel of a rounded rectangle stays empty
//	ft:id=lustre.overlay.roundrect_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectCornerIsNotFilled(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 4, opaqueRed, clearColour)
	if got := o.Img.RGBAAt(4, 3); got.A != 0 {
		t.Fatalf("corner = %+v, want empty", got)
	}
}

// TestDrawRoundRectSquareCornerIsFilled
//
//	tests: Overlay.DrawRoundRect
//	behaviour: with radius zero the same corner pixel takes the fill
//	anti-test of: TestDrawRoundRectCornerIsNotFilled
//	ft:id=lustre.overlay.roundrect_square_corner
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectSquareCornerIsFilled(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 0, opaqueRed, clearColour)
	want := color.RGBA{R: 200, A: 255}
	if got := o.Img.RGBAAt(4, 3); got != want {
		t.Fatalf("corner = %+v, want %+v", got, want)
	}
}

// TestDrawRoundRectBorderColoursEdge
//
//	tests: Overlay.DrawRoundRect
//	behaviour: an opaque border colours the edge pixel and not the centre
//	ft:id=lustre.overlay.roundrect_border
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectBorderColoursEdge(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 4, opaqueRed, opaqueGreen)
	border := color.RGBA{G: 255, A: 255}
	if got := o.Img.RGBAAt(16, 3); got != border {
		t.Fatalf("edge = %+v, want border %+v", got, border)
	}
	if got := o.Img.RGBAAt(16, 8); got.G != 0 {
		t.Fatalf("centre = %+v, want no border colour", got)
	}
}

// TestDrawRoundRectWithoutBorderKeepsFillOnEdge
//
//	tests: Overlay.DrawRoundRect
//	behaviour: with a transparent border the edge pixel keeps the fill
//	anti-test of: TestDrawRoundRectBorderColoursEdge
//	ft:id=lustre.overlay.roundrect_no_border
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectWithoutBorderKeepsFillOnEdge(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(4, 3, 24, 10, 4, opaqueRed, clearColour)
	want := color.RGBA{R: 200, A: 255}
	if got := o.Img.RGBAAt(16, 3); got != want {
		t.Fatalf("edge = %+v, want fill %+v", got, want)
	}
}

// TestDrawRoundRectClipsAtImageEdge
//
//	tests: Overlay.DrawRoundRect
//	behaviour: a rectangle hanging off the top left still fills its visible part
//	ft:id=lustre.overlay.roundrect_clipped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectClipsAtImageEdge(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(-10, -10, 20, 20, 2, opaqueRed, clearColour)
	if got := o.Img.RGBAAt(2, 2); got.A != 255 {
		t.Fatalf("visible pixel = %+v, want filled", got)
	}
	if got := o.Img.RGBAAt(12, 12); got.A != 0 {
		t.Fatalf("pixel past the rectangle = %+v, want empty", got)
	}
}

// TestDrawRoundRectFullyOutsideDrawsNothing
//
//	tests: Overlay.DrawRoundRect
//	behaviour: a rectangle wholly beyond the image changes no pixel
//	anti-test of: TestDrawRoundRectClipsAtImageEdge
//	ft:id=lustre.overlay.roundrect_outside
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawRoundRectFullyOutsideDrawsNothing(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(100, 100, 20, 20, 2, opaqueRed, opaqueGreen)
	o.DrawRoundRect(-100, -100, 20, 20, 2, opaqueRed, opaqueGreen)
	if box := inkOf(o); box.count != 0 {
		t.Fatalf("%d pixels inked, want 0", box.count)
	}
}

// TestDrawDividerWritesOneRow
//
//	tests: Overlay.DrawDivider
//	behaviour: a divider inks exactly its w pixels on its row and no others
//	ft:id=lustre.overlay.divider_extent
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawDividerWritesOneRow(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawDivider(4, 5, 10)
	box := inkOf(o)
	if box.count != 10 || box.minX != 4 || box.maxX != 13 {
		t.Fatalf("ink = %+v, want 10 pixels over x 4 to 13", box)
	}
	if box.minY != 5 || box.maxY != 5 {
		t.Fatalf("ink rows %d to %d, want only row 5", box.minY, box.maxY)
	}
	if got := o.Img.RGBAAt(4, 5); got.A < hairlineAlpha-1 || got.R < 254 {
		t.Fatalf("hairline pixel = %+v, want faint white", got)
	}
}

// TestDrawDividerZeroWidthDrawsNothing
//
//	tests: Overlay.DrawDivider
//	behaviour: a divider of width zero inks no pixel
//	anti-test of: TestDrawDividerWritesOneRow
//	ft:id=lustre.overlay.divider_zero_width
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawDividerZeroWidthDrawsNothing(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawDivider(4, 5, 0)
	if box := inkOf(o); box.count != 0 {
		t.Fatalf("%d pixels inked, want 0", box.count)
	}
}

// TestDrawDividerClipsAtRightEdge
//
//	tests: Overlay.DrawDivider
//	behaviour: a divider running off the right edge inks only the visible part
//	ft:id=lustre.overlay.divider_clipped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawDividerClipsAtRightEdge(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawDivider(28, 5, 10)
	box := inkOf(o)
	if box.count != 4 || box.minX != 28 || box.maxX != testWidth-1 {
		t.Fatalf("ink = %+v, want 4 pixels over x 28 to 31", box)
	}
}

// TestDrawDividerFitsWhenWideEnough
//
//	tests: Overlay.DrawDivider
//	behaviour: the same divider on a wider image inks all ten pixels
//	anti-test of: TestDrawDividerClipsAtRightEdge
//	ft:id=lustre.overlay.divider_unclipped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawDividerFitsWhenWideEnough(t *testing.T) {
	o := newTestOverlay(testWidth*2, testHeight)
	o.DrawDivider(28, 5, 10)
	if box := inkOf(o); box.count != 10 {
		t.Fatalf("%d pixels inked, want 10", box.count)
	}
}

// TestMeasureTextUsesFaceAdvance
//
//	tests: Overlay.MeasureText
//	behaviour: an n rune ASCII string measures n times the Face7x13 advance
//	ft:id=lustre.overlay.measure_advance
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestMeasureTextUsesFaceAdvance(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	for _, text := range []string{"a", "ab", "abc", "Hello", "a b c d"} {
		want := len(text) * glyphAdvance
		if got := o.MeasureText(basicfont.Face7x13, text); got != want {
			t.Fatalf("MeasureText(%q) = %d, want %d", text, got, want)
		}
	}
}

// TestMeasureTextEmptyIsZeroAndLongerIsWider
//
//	tests: Overlay.MeasureText
//	behaviour: an empty string measures zero and a longer one measures wider
//	anti-test of: TestMeasureTextUsesFaceAdvance
//	ft:id=lustre.overlay.measure_empty_longer
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestMeasureTextEmptyIsZeroAndLongerIsWider(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	if got := o.MeasureText(basicfont.Face7x13, ""); got != 0 {
		t.Fatalf("empty = %d, want 0", got)
	}
	short := o.MeasureText(basicfont.Face7x13, "ab")
	long := o.MeasureText(basicfont.Face7x13, "abcd")
	if long <= short {
		t.Fatalf("long %d not wider than short %d", long, short)
	}
}

// TestMeasureTextNilFaceCountsBytes
//
//	tests: Overlay.MeasureText
//	behaviour: with no face the width is seven pixels per byte of the string
//	ft:id=lustre.overlay.measure_nil_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=covered-in-table
//	added: 2026-12-20
func TestMeasureTextNilFaceCountsBytes(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	table := map[string]int{"": 0, "ab": 14, "abcde": 35, "é": 14}
	for text, want := range table {
		if got := o.MeasureText(nil, text); got != want {
			t.Fatalf("MeasureText(nil, %q) = %d, want %d", text, got, want)
		}
	}
}

// TestDrawTextInksInsideGlyphBox
//
//	tests: Overlay.DrawText
//	behaviour: text inks pixels, and only inside the box its dot and metrics give
//	ft:id=lustre.overlay.text_glyph_box
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextInksInsideGlyphBox(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawText(basicfont.Face7x13, 4, 12, "HI", opaqueWhite)
	box := inkOf(o)
	if box.count == 0 {
		t.Fatal("no ink drawn")
	}
	right := 4 + 2*glyphAdvance
	if box.minX < 4 || box.maxX >= right {
		t.Fatalf("ink x %d to %d outside 4 to %d", box.minX, box.maxX, right)
	}
	if box.minY < 12-ascentRows || box.maxY >= 12+descentRows {
		t.Fatalf("ink y %d to %d outside the glyph rows", box.minY, box.maxY)
	}
}

// TestDrawTextNilFaceDrawsNothing
//
//	tests: Overlay.DrawText
//	behaviour: with no face the same call leaves the image empty
//	anti-test of: TestDrawTextInksInsideGlyphBox
//	ft:id=lustre.overlay.text_nil_face
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextNilFaceDrawsNothing(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawText(nil, 4, 12, "HI", opaqueWhite)
	o.DrawTextCentered(nil, 0, 0, testWidth, testHeight, "HI", opaqueWhite)
	if box := inkOf(o); box.count != 0 {
		t.Fatalf("%d pixels inked, want 0", box.count)
	}
}

// TestDrawTextClipsAtImageEdge
//
//	tests: Overlay.DrawText
//	behaviour: text running off the right edge keeps only its visible ink
//	ft:id=lustre.overlay.text_clipped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextClipsAtImageEdge(t *testing.T) {
	clipped := newTestOverlay(testWidth, testHeight)
	clipped.DrawText(basicfont.Face7x13, 28, 12, "HHHH", opaqueWhite)
	box := inkOf(clipped)
	if box.count == 0 || box.minX < 28 {
		t.Fatalf("clipped ink = %+v, want some ink at x >= 28", box)
	}
	if len(clipped.Img.Pix) != testWidth*testHeight*4 {
		t.Fatalf("pixel buffer resized to %d", len(clipped.Img.Pix))
	}
}

// TestDrawTextInsideImageInksMore
//
//	tests: Overlay.DrawText
//	behaviour: the same text fully inside the image inks more pixels
//	anti-test of: TestDrawTextClipsAtImageEdge
//	ft:id=lustre.overlay.text_unclipped
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextInsideImageInksMore(t *testing.T) {
	clipped := newTestOverlay(testWidth, testHeight)
	whole := newTestOverlay(testWidth, testHeight)
	clipped.DrawText(basicfont.Face7x13, 28, 12, "HHHH", opaqueWhite)
	whole.DrawText(basicfont.Face7x13, 0, 12, "HHHH", opaqueWhite)
	if inkOf(whole).count <= inkOf(clipped).count {
		t.Fatalf("whole %d not more than clipped %d",
			inkOf(whole).count, inkOf(clipped).count)
	}
}

// TestDrawTextCenteredBalancesMargins
//
//	tests: Overlay.DrawTextCentered
//	behaviour: centred text has left and right margins within two pixels
//	ft:id=lustre.overlay.text_centred
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextCenteredBalancesMargins(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawTextCentered(basicfont.Face7x13, 0, 0, testWidth, testHeight,
		"HHH", opaqueWhite)
	box := inkOf(o)
	if box.count == 0 {
		t.Fatal("no ink drawn")
	}
	left, right := box.minX, testWidth-1-box.maxX
	if left-right > marginSlack || right-left > marginSlack {
		t.Fatalf("margins left %d right %d differ by more than %d",
			left, right, marginSlack)
	}
	if box.minY < 0 || box.maxY >= testHeight {
		t.Fatalf("ink rows %d to %d leave the rectangle", box.minY, box.maxY)
	}
}

// TestDrawTextAtOriginIsNotCentred
//
//	tests: Overlay.DrawText, Overlay.DrawTextCentered
//	behaviour: the same text drawn at the origin has lopsided margins
//	anti-test of: TestDrawTextCenteredBalancesMargins
//	ft:id=lustre.overlay.text_not_centred
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestDrawTextAtOriginIsNotCentred(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawText(basicfont.Face7x13, 0, 12, "HHH", opaqueWhite)
	box := inkOf(o)
	left, right := box.minX, testWidth-1-box.maxX
	if right-left <= marginSlack {
		t.Fatalf("margins left %d right %d, want a lopsided pair", left, right)
	}
}

// TestDrawTextCenteredMovesWithRectangle
//
//	tests: Overlay.DrawTextCentered
//	behaviour: centring in a rectangle on the right puts the ink inside it
//	ft:id=lustre.overlay.text_centred_offset
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-20
func TestDrawTextCenteredMovesWithRectangle(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawTextCentered(basicfont.Face7x13, 16, 0, 16, testHeight,
		"H", opaqueWhite)
	box := inkOf(o)
	if box.count == 0 || box.minX < 16 {
		t.Fatalf("ink = %+v, want ink only at x >= 16", box)
	}
	left, right := box.minX-16, testWidth-1-box.maxX
	if left-right > marginSlack || right-left > marginSlack {
		t.Fatalf("margins left %d right %d differ by more than %d",
			left, right, marginSlack)
	}
}

// TestClearEmptiesEveryPixel
//
//	tests: Overlay.Clear
//	behaviour: Clear turns a drawn image back to all zero bytes
//	ft:id=lustre.overlay.clear
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	ft:no-antitest=already-negative-case
//	added: 2026-12-20
func TestClearEmptiesEveryPixel(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	o.DrawRoundRect(2, 2, 20, 10, 3, opaqueRed, opaqueGreen)
	o.DrawText(basicfont.Face7x13, 4, 12, "Hi", opaqueWhite)
	if inkOf(o).count == 0 {
		t.Fatal("nothing drawn before Clear")
	}
	o.Clear()
	for offset, value := range o.Img.Pix {
		if value != 0 {
			t.Fatalf("byte %d = %d after Clear, want 0", offset, value)
		}
	}
	if len(o.Img.Pix) != testWidth*testHeight*4 {
		t.Fatalf("Clear resized the buffer to %d", len(o.Img.Pix))
	}
}

// TestNeedsUploadReportsChangedKeyOnce
//
//	tests: Overlay.NeedsUpload
//	behaviour: a new key needs upload once and the same key again does not
//	ft:id=lustre.overlay.needs_upload_once
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNeedsUploadReportsChangedKeyOnce(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	if !o.NeedsUpload("a") {
		t.Fatal("first key a: want true")
	}
	if o.NeedsUpload("a") {
		t.Fatal("repeated key a: want false")
	}
}

// TestNeedsUploadReportsEachChange
//
//	tests: Overlay.NeedsUpload
//	behaviour: each key that differs from the last needs upload, even a return
//	anti-test of: TestNeedsUploadReportsChangedKeyOnce
//	ft:id=lustre.overlay.needs_upload_changes
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
//	added: 2026-12-20
func TestNeedsUploadReportsEachChange(t *testing.T) {
	o := newTestOverlay(testWidth, testHeight)
	for step, key := range []string{"a", "b", "a"} {
		if !o.NeedsUpload(key) {
			t.Fatalf("step %d key %q: want true", step, key)
		}
	}
}
