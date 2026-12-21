// Package overlay provides an alpha-blended, anti-aliased RGBA overlay
// surface with macOS SF Pro/Mono typography and rounded-rect drawing primitives
// shared by GoGPU Slayer-engine front-ends.
package overlay

import (
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"github.com/gogpu/gputypes"
	"github.com/gogpu/wgpu"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed overlay.wgsl
var overlayWGSL string

// Overlay owns an RGBA8 GPU texture, SF Pro/Mono font faces, and an
// alpha-blended fullscreen render pipeline targeting a caller-supplied surface.
type Overlay struct {
	Width  int
	Height int

	FaceUI    font.Face
	FaceTitle font.Face
	FaceSmall font.Face
	FaceMono  font.Face

	Img      *image.RGBA
	tex      *wgpu.Texture
	view     *wgpu.TextureView
	layout   *wgpu.BindGroupLayout
	group    *wgpu.BindGroup
	pipeline *wgpu.RenderPipeline
	lastKey  string
}

// loadFace returns a font face at size points (72 DPI, full hinting) from
// the first path in paths that reads and parses as an OpenType font. It
// returns nil when no path works, so callers must tolerate a nil face.
func loadFace(paths []string, size float64) font.Face {
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		f, err := opentype.Parse(data)
		if err != nil {
			continue
		}
		face, err := opentype.NewFace(f, &opentype.FaceOptions{
			Size:    size,
			DPI:     72,
			Hinting: font.HintingFull,
		})
		if err == nil {
			return face
		}
	}
	return nil
}

// New creates an Overlay of dimensions width x height targeting format.
func New(
	dev *wgpu.Device,
	format gputypes.TextureFormat,
	sampler *wgpu.Sampler,
	width, height int,
) (*Overlay, error) {
	if dev == nil || sampler == nil {
		return nil, fmt.Errorf(
			"overlay: device and sampler are required")
	}
	if width < 1 || height < 1 {
		return nil, fmt.Errorf(
			"overlay: invalid dimensions %dx%d", width, height)
	}
	mod, err := dev.CreateShaderModule(&wgpu.ShaderModuleDescriptor{
		Label: "lustre overlay shader",
		WGSL:  overlayWGSL,
	})
	if err != nil {
		return nil, fmt.Errorf("overlay shader: %w", err)
	}
	defer mod.Release()

	filtering := gputypes.SamplerBindingTypeFiltering
	layout, err := dev.CreateBindGroupLayout(
		&wgpu.BindGroupLayoutDescriptor{
			Label: "lustre overlay layout",
			Entries: []gputypes.BindGroupLayoutEntry{
				{
					Binding:    0,
					Visibility: wgpu.ShaderStageFragment,
					Texture: &gputypes.TextureBindingLayout{
						SampleType: gputypes.
							TextureSampleTypeFloat,
						ViewDimension: gputypes.
							TextureViewDimension2D,
					},
				},
				{
					Binding:    1,
					Visibility: wgpu.ShaderStageFragment,
					Sampler: &gputypes.SamplerBindingLayout{
						Type: filtering,
					},
				},
			},
		})
	if err != nil {
		return nil, err
	}

	pipeLayout, err := dev.CreatePipelineLayout(
		&wgpu.PipelineLayoutDescriptor{
			BindGroupLayouts: []*wgpu.BindGroupLayout{layout},
		})
	if err != nil {
		layout.Release()
		return nil, err
	}
	defer pipeLayout.Release()

	blend := gputypes.BlendState{
		Color: gputypes.BlendComponent{
			SrcFactor: gputypes.BlendFactorSrcAlpha,
			DstFactor: gputypes.BlendFactorOneMinusSrcAlpha,
			Operation: gputypes.BlendOperationAdd,
		},
		Alpha: gputypes.BlendComponent{
			SrcFactor: gputypes.BlendFactorOne,
			DstFactor: gputypes.BlendFactorOneMinusSrcAlpha,
			Operation: gputypes.BlendOperationAdd,
		},
	}
	pipeline, err := dev.CreateRenderPipeline(
		&wgpu.RenderPipelineDescriptor{
			Label:  "lustre overlay pipeline",
			Layout: pipeLayout,
			Vertex: wgpu.VertexState{
				Module:     mod,
				EntryPoint: "vs_overlay",
			},
			Primitive: gputypes.PrimitiveState{
				Topology: gputypes.
					PrimitiveTopologyTriangleList,
				FrontFace: gputypes.FrontFaceCCW,
				CullMode:  gputypes.CullModeNone,
			},
			Multisample: gputypes.MultisampleState{
				Count: 1,
				Mask:  0xffffffff,
			},
			Fragment: &wgpu.FragmentState{
				Module:     mod,
				EntryPoint: "fs_overlay",
				Targets: []gputypes.ColorTargetState{{
					Format:    format,
					WriteMask: gputypes.ColorWriteMaskAll,
					Blend:     &blend,
				}},
			},
		})
	if err != nil {
		layout.Release()
		return nil, fmt.Errorf("overlay pipeline: %w", err)
	}

	tex, err := dev.CreateTexture(&wgpu.TextureDescriptor{
		Label: "lustre overlay texture",
		Size: wgpu.Extent3D{
			Width:              uint32(width),
			Height:             uint32(height),
			DepthOrArrayLayers: 1,
		},
		MipLevelCount: 1,
		SampleCount:   1,
		Dimension:     wgpu.TextureDimension2D,
		Format:        wgpu.TextureFormatRGBA8Unorm,
		Usage: gputypes.TextureUsageTextureBinding |
			gputypes.TextureUsageCopyDst,
	})
	if err != nil {
		pipeline.Release()
		layout.Release()
		return nil, err
	}
	view, err := dev.CreateTextureView(tex, nil)
	if err != nil {
		tex.Release()
		pipeline.Release()
		layout.Release()
		return nil, err
	}
	group, err := dev.CreateBindGroup(&wgpu.BindGroupDescriptor{
		Label:  "lustre overlay group",
		Layout: layout,
		Entries: []wgpu.BindGroupEntry{
			{Binding: 0, TextureView: view},
			{Binding: 1, Sampler: sampler},
		},
	})
	if err != nil {
		view.Release()
		tex.Release()
		pipeline.Release()
		layout.Release()
		return nil, err
	}

	uiFonts := []string{
		"/System/Library/Fonts/SFNS.ttf",
		"/System/Library/Fonts/Supplemental/Arial.ttf",
	}
	monoFonts := []string{
		"/System/Library/Fonts/SFNSMono.ttf",
		"/System/Library/Fonts/SFNS.ttf",
	}
	return &Overlay{
		Width:     width,
		Height:    height,
		FaceUI:    loadFace(uiFonts, 13),
		FaceTitle: loadFace(uiFonts, 14),
		FaceSmall: loadFace(uiFonts, 11),
		FaceMono:  loadFace(monoFonts, 12),
		Img:       image.NewRGBA(image.Rect(0, 0, width, height)),
		tex:       tex,
		view:      view,
		layout:    layout,
		group:     group,
		pipeline:  pipeline,
	}, nil
}

// Release frees GPU resources and font faces owned by the overlay.
func (o *Overlay) Release() {
	if o == nil {
		return
	}
	faces := []font.Face{
		o.FaceUI, o.FaceTitle, o.FaceSmall, o.FaceMono,
	}
	for _, f := range faces {
		if f != nil {
			_ = f.Close()
		}
	}
	if o.group != nil {
		o.group.Release()
	}
	if o.view != nil {
		o.view.Release()
	}
	if o.tex != nil {
		o.tex.Release()
	}
	if o.pipeline != nil {
		o.pipeline.Release()
	}
	if o.layout != nil {
		o.layout.Release()
	}
}

// Clear empties the CPU backing RGBA image.
func (o *Overlay) Clear() {
	clear(o.Img.Pix)
}

// NeedsUpload checks key against the last uploaded key and records it when
// changed.
func (o *Overlay) NeedsUpload(key string) bool {
	if key == o.lastKey {
		return false
	}
	o.lastKey = key
	return true
}

// Upload copies Img into the resident GPU texture.
func (o *Overlay) Upload(queue *wgpu.Queue) error {
	return queue.WriteTexture(
		&wgpu.ImageCopyTexture{Texture: o.tex},
		o.Img.Pix,
		&wgpu.ImageDataLayout{
			Offset:       0,
			BytesPerRow:  uint32(o.Width * 4),
			RowsPerImage: uint32(o.Height),
		},
		&wgpu.Extent3D{
			Width:              uint32(o.Width),
			Height:             uint32(o.Height),
			DepthOrArrayLayers: 1,
		},
	)
}

// DrawInto records the overlay draw call inside an already-open render pass.
func (o *Overlay) DrawInto(pass *wgpu.RenderPassEncoder) {
	pass.SetPipeline(o.pipeline)
	pass.SetBindGroup(0, o.group, nil)
	pass.Draw(gputypes.DrawArgs{VertexCount: 3, InstanceCount: 1})
}

// DrawPass opens a LoadOpLoad render pass on target and draws the overlay.
func (o *Overlay) DrawPass(
	enc *wgpu.CommandEncoder,
	target *wgpu.TextureView,
) error {
	pass, err := enc.BeginRenderPass(&wgpu.RenderPassDescriptor{
		Label: "lustre overlay pass",
		ColorAttachments: []wgpu.RenderPassColorAttachment{{
			View:    target,
			LoadOp:  gputypes.LoadOpLoad,
			StoreOp: gputypes.StoreOpStore,
		}},
	})
	if err != nil {
		return err
	}
	o.DrawInto(pass)
	return pass.End()
}

// BlendPixel alpha-blends a single pixel into Img.
func (o *Overlay) BlendPixel(x, y int, r, g, b, a uint8) {
	if x < 0 || y < 0 || x >= o.Width || y >= o.Height || a == 0 {
		return
	}
	off := (y*o.Width + x) * 4
	sa := float64(a) / 255.0
	da := float64(o.Img.Pix[off+3]) / 255.0
	oa := sa + da*(1-sa)
	pix := o.Img.Pix
	pix[off] = uint8(
		(float64(r)*sa + float64(pix[off])*da*(1-sa)) / oa)
	pix[off+1] = uint8(
		(float64(g)*sa + float64(pix[off+1])*da*(1-sa)) / oa)
	pix[off+2] = uint8(
		(float64(b)*sa + float64(pix[off+2])*da*(1-sa)) / oa)
	o.Img.Pix[off+3] = uint8(oa * 255.0)
}

// roundRectSDF returns the signed distance from point (px, py) to the edge
// of a rounded rectangle centred on (cx, cy) with half-extents hw and hh and
// corner radius rad, all in pixels. The value is negative inside the shape.
// The caller must keep rad no larger than the smaller half-extent.
func roundRectSDF(px, py, cx, cy, hw, hh, rad float64) float64 {
	dx := math.Abs(px-cx) - (hw - rad)
	dy := math.Abs(py-cy) - (hh - rad)
	out := math.Hypot(math.Max(dx, 0), math.Max(dy, 0))
	in := math.Min(math.Max(dx, dy), 0)
	return out + in - rad
}

// DrawRoundRect draws an anti-aliased rounded rectangle with optional 1px
// border.
func (o *Overlay) DrawRoundRect(
	x, y, w, ht int,
	rad float64,
	fill, border color.NRGBA,
) {
	cx := float64(x) + float64(w)*0.5
	cy := float64(y) + float64(ht)*0.5
	hw := float64(w) * 0.5
	hh := float64(ht) * 0.5

	x0, y0 := max(0, x-1), max(0, y-1)
	x1, y1 := min(o.Width, x+w+1), min(o.Height, y+ht+1)
	for py := y0; py < y1; py++ {
		for px := x0; px < x1; px++ {
			d := roundRectSDF(
				float64(px)+0.5, float64(py)+0.5,
				cx, cy, hw, hh, rad)
			if d < 1.0 {
				o.blendEdge(px, py, d, fill, border)
			}
		}
	}
}

// blendEdge blends the fill and border colours into pixel (px, py) given d,
// the signed distance from roundRectSDF. Fill coverage falls off across the
// edge; the border is a one pixel band centred half a pixel inside it.
func (o *Overlay) blendEdge(
	px, py int,
	d float64,
	fill, border color.NRGBA,
) {
	cov := math.Max(0, math.Min(1, 0.5-d))
	if cov > 0 && fill.A > 0 {
		o.BlendPixel(px, py, fill.R, fill.G, fill.B,
			uint8(float64(fill.A)*cov))
	}
	if border.A > 0 {
		bcov := math.Max(0, math.Min(1, 1.0-math.Abs(d+0.5)))
		if bcov > 0 {
			o.BlendPixel(px, py, border.R, border.G, border.B,
				uint8(float64(border.A)*bcov))
		}
	}
}

// DrawDivider draws a subtle horizontal hairline divider.
func (o *Overlay) DrawDivider(x, y, w int) {
	for px := x; px < x+w; px++ {
		o.BlendPixel(px, y, 255, 255, 255, 18)
	}
}

// MeasureText returns the pixel advance width of s in face.
func (o *Overlay) MeasureText(face font.Face, s string) int {
	if face == nil {
		return len(s) * 7
	}
	return font.MeasureString(face, s).Ceil()
}

// DrawText draws s at baseline dot (x, y) using face.
func (o *Overlay) DrawText(
	face font.Face,
	x, y int,
	s string,
	col color.NRGBA,
) {
	if face == nil {
		return
	}
	d := font.Drawer{
		Dst:  o.Img,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, y),
	}
	d.DrawString(s)
}

// DrawTextCentered draws s centered inside rectangle (x, y, w, ht).
func (o *Overlay) DrawTextCentered(
	face font.Face,
	x, y, w, ht int,
	s string,
	col color.NRGBA,
) {
	if face == nil {
		return
	}
	tw := o.MeasureText(face, s)
	m := face.Metrics()
	ascent := m.Ascent.Ceil()
	descent := m.Descent.Ceil()
	o.DrawText(face, x+(w-tw)/2, y+(ht+ascent-descent)/2, s, col)
}
