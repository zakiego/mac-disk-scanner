package main

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
)

// The palette colors the largest children of a folder; the rest, and
// grouped small files, are gray. Rows and the chart share it, so a row's
// color is its slice of the ring.
var (
	paletteLight = []ui.Color{
		ui.Hex("#3B82F6"), ui.Hex("#8B5CF6"), ui.Hex("#EC4899"), ui.Hex("#F97316"),
		ui.Hex("#EAB308"), ui.Hex("#10B981"), ui.Hex("#06B6D4"), ui.Hex("#6366F1"),
	}
	paletteDark = []ui.Color{
		ui.Hex("#60A5FA"), ui.Hex("#A78BFA"), ui.Hex("#F472B6"), ui.Hex("#FB923C"),
		ui.Hex("#FACC15"), ui.Hex("#34D399"), ui.Hex("#22D3EE"), ui.Hex("#818CF8"),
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

// segment is one slice of the sunburst: a child of the folder shown (ring
// 0) or a grandchild (ring 1), from angle a0 to a1 in radians, clockwise
// from the top.
type segment struct {
	node   *scanner.Node
	parent int // index of the ring-0 segment a ring-1 segment sits on
	a0, a1 float64
	ring   int
	color  ui.Color
}

// minSweep hides slices too thin to see or point at.
const minSweep = 0.006

// layoutSegments lays out two rings for cur: its children, and inside
// each child's slice, that child's own children.
func layoutSegments(t *ui.Theme, cur *scanner.Node) []segment {
	if cur == nil || cur.Size <= 0 {
		return nil
	}
	var segs []segment
	total := float64(cur.Size)
	a := 0.0
	bg := t.Background
	for i, n := range cur.Children {
		sweep := float64(n.Size) / total * 2 * math.Pi
		if sweep < minSweep {
			break // sorted, so the rest are thinner still
		}
		col := colorFor(t, i, n)
		segs = append(segs, segment{node: n, a0: a, a1: a + sweep, color: col, parent: -1})
		parent := len(segs) - 1
		if n.Size > 0 {
			b := a
			outer := col.Mix(bg, 0.4)
			for _, g := range n.Children {
				gs := float64(g.Size) / float64(n.Size) * sweep
				if gs < minSweep {
					break
				}
				segs = append(segs, segment{node: g, a0: b, a1: b + gs, ring: 1, color: outer, parent: parent})
				b += gs
			}
		}
		a += sweep
	}
	return segs
}

// ringRadii returns the inner and outer radius of a ring for a chart of
// the given size.
func ringRadii(size float32, ring int) (float32, float32) {
	r := size / 2
	if ring == 0 {
		return r * 0.44, r * 0.72
	}
	return r*0.72 + 3, r * 0.97
}

// segmentAt returns the index of the segment under the point (x, y),
// relative to the chart's box, or -1.
func segmentAt(segs []segment, size, x, y float32) int {
	cx, cy := size/2, size/2
	dx, dy := float64(x-cx), float64(y-cy)
	d := float32(math.Hypot(dx, dy))
	ang := math.Atan2(dx, -dy)
	if ang < 0 {
		ang += 2 * math.Pi
	}
	for i, s := range segs {
		r0, r1 := ringRadii(size, s.ring)
		if d >= r0 && d <= r1 && ang >= s.a0 && ang < s.a1 {
			return i
		}
	}
	return -1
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

// sunburst draws the chart of cur and returns the folder clicked in it, if
// any. hover names the node highlighted from outside (a hovered row); it
// returns the node under the pointer, for the rows to highlight.
func (a *app) sunburst(c *ui.Context, cur *scanner.Node, size float32, rowHover *scanner.Node) (clicked, hovered *scanner.Node) {
	t := c.Theme()
	segs := layoutSegments(t, cur)

	box := ui.Box(c.Key(cur)).Size(size, size).Label("Usage chart of " + cur.Name).
		Transition(ui.ElementTransition{
			Duration: 380 * time.Millisecond,
			Enter:    &ui.Motion{Scale: 0.92, Opacity: 0, Rotate: -12},
		})
	hi := -1
	if x, y, over := box.PointerPosition(); over {
		hi = segmentAt(segs, size, x, y)
	}
	if hi >= 0 {
		hovered = segs[hi].node
		if hovered.IsDir() && !hovered.Denied {
			box.Cursor(ui.CursorPointer)
		}
		if box.Clicked() && hovered.IsDir() {
			clicked = hovered
		}
	}
	focus := hovered
	if focus == nil {
		focus = rowHover
	}
	// A hovered ring-1 slice lights up its ring-0 parent too.
	focusParent := -1
	for i, s := range segs {
		if s.node == focus {
			if s.ring == 1 {
				focusParent = s.parent
			} else {
				focusParent = i
			}
			break
		}
	}

	track := t.Border.Alpha(0.35)
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		// Faint tracks behind both rings.
		for ring := range 2 {
			r0, r1 := ringRadii(size, ring)
			p.FillPath(arcPath(cx, cy, r0, r1, 0, 2*math.Pi), track)
		}
		const gap = 0.004
		for i, s := range segs {
			r0, r1 := ringRadii(size, s.ring)
			col := s.color
			lit := s.node == focus || (s.ring == 0 && i == focusParent)
			if focus != nil && !lit && !(s.ring == 1 && s.parent == focusParent) {
				col = col.Alpha(0.35)
			}
			if s.node == focus {
				r1 += 4
			}
			a0, a1 := s.a0+gap, s.a1-gap
			if a1 <= a0 {
				a0, a1 = s.a0, s.a1
			}
			p.FillPath(arcPath(cx, cy, r0, r1, a0, a1), col)
		}
	})

	// The middle says what is pointed at, or the folder's total.
	box.Children(func() {
		ui.Column(c).Attach(ui.AnchorCenter, ui.AnchorCenter).AlignItems(ui.Center).Gap(2).
			MaxWidth(size * 0.4).IgnoreInput(true).Children(func() {
			n, sub := cur, plural(cur.Items(), "item", "items")
			if focus != nil {
				n, sub = focus, percent(focus.Size, cur.Size)
			}
			ui.Text(c, humanBytes(n.Size)).FontSize(22).Bold().FontFeatures("tnum").SingleLine()
			if focus != nil {
				ui.Text(c, rowName(focus)).FontSize(12).FontWeight(500).SingleLine().TruncateMiddle()
			}
			ui.Text(c, sub).FontSize(12).TextColor(t.TextMuted).SingleLine()
		})
	})
	return clicked, hovered
}
