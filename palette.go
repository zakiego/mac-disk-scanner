package main

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
)

// The palette colors the largest children of a folder; the rest, and
// grouped small files, are gray. The usage bar, its legend and the rows
// share it.
var (
	paletteLight = []ui.Color{
		ui.Hex("#4290F0"), ui.Hex("#2FA89B"), ui.Hex("#E9A23B"),
		ui.Hex("#D37536"), ui.Hex("#E8649D"), ui.Hex("#4CB782"),
	}
	paletteDark = []ui.Color{
		ui.Hex("#5AA0F5"), ui.Hex("#50C3B6"), ui.Hex("#F5B647"),
		ui.Hex("#E08A4E"), ui.Hex("#EE7BAD"), ui.Hex("#5FC794"),
	}
)

// colorFor is the color of the i-th child (largest first).
func colorFor(t *ui.Theme, i int, n *scanner.Node) ui.Color {
	pal := paletteLight
	if t.Dark {
		pal = paletteDark
	}
	if n.Kind == scanner.SmallFiles || i >= len(pal) {
		return t.TextMuted.Alpha(0.45)
	}
	return pal[i]
}

// arcPath builds an annular sector centered on (cx, cy).
func arcPath(cx, cy, r0, r1 float32, a0, a1 float64) *ui.Path {
	var p ui.Path
	steps := max(2, int((a1-a0)*float64(r1)/3))
	pt := func(r float32, a float64) (float32, float32) {
		return cx + r*float32(math.Sin(a)), cy - r*float32(math.Cos(a))
	}
	x, y := pt(r1, a0)
	p.MoveTo(x, y)
	for i := 1; i <= steps; i++ {
		x, y = pt(r1, a0+(a1-a0)*float64(i)/float64(steps))
		p.LineTo(x, y)
	}
	for i := steps; i >= 0; i-- {
		x, y = pt(r0, a0+(a1-a0)*float64(i)/float64(steps))
		p.LineTo(x, y)
	}
	p.Close()
	return &p
}
