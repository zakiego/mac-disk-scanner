package main

import (
	_ "embed"
	"fmt"
	"math"
	"os"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
)

var (
	//go:embed icons/folder.svg
	folderSVG []byte
	//go:embed icons/file.svg
	fileSVG []byte
	//go:embed icons/files.svg
	filesSVG []byte
	//go:embed icons/lock.svg
	lockSVG []byte
	//go:embed icons/reveal.svg
	revealSVG []byte
	//go:embed icons/home.svg
	homeSVG []byte
	//go:embed icons/disk.svg
	diskSVG []byte
	//go:embed icons/chevron.svg
	chevronSVG []byte
	//go:embed icons/open.svg
	openSVG []byte

	folderIcon  = ui.MustParseSVG(folderSVG)
	fileIcon    = ui.MustParseSVG(fileSVG)
	filesIcon   = ui.MustParseSVG(filesSVG)
	lockIcon    = ui.MustParseSVG(lockSVG)
	revealIcon  = ui.MustParseSVG(revealSVG)
	homeIcon    = ui.MustParseSVG(homeSVG)
	diskIcon    = ui.MustParseSVG(diskSVG)
	chevronIcon = ui.MustParseSVG(chevronSVG)
	openIcon    = ui.MustParseSVG(openSVG)
)

const chartSize = 232

// Motion curves: a strong ease-out for presses and entrances, and CSS's
// ease for color changes.
var (
	easeOut = ui.CubicBezier(0.23, 1, 0.32, 1)
	easeCSS = ui.CubicBezier(0.25, 0.1, 0.25, 1)
)

// pressable gives a custom pressable the same feedback as a button: it
// shrinks a little while pressed, less for big surfaces. MyGo skips the
// motion when the desktop asks for less.
func pressable(e ui.Element, scale float32) ui.Element {
	target := float32(1)
	if e.Pressed() {
		target = scale
	}
	s := e.AnimateWith("press", target, 160*time.Millisecond, easeOut)
	return e.Scale(s, s)
}

// surfaces are the two background levels: the window, and the cards on it.
func surfaces(t *ui.Theme) (window, card ui.Color) {
	if t.Dark {
		return t.Background, t.Background.Mix(t.Text, 0.06)
	}
	return t.Background.Mix(t.Text, 0.035), t.Background
}

// card styles e as a panel: a hairline ring and one small shadow.
func card(t *ui.Theme, e ui.Element) ui.Element {
	_, bg := surfaces(t)
	ring, shadow := ui.RGBA(0, 0, 0, 0.10), ui.RGBA(0, 0, 0, 0.05)
	if t.Dark {
		ring, shadow = t.Border, ui.RGBA(0, 0, 0, 0.3)
	}
	return e.Background(bg).Radius(12).Border(1, ring).Shadow(0, 1, 2, 0, shadow)
}

// logo is the app's mark: a small segmented ring.
func logo(c *ui.Context, size float32) {
	pal := paletteFor(c.Theme())
	ui.Box(c).Size(size, size).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		stops := []float64{0, 0.42, 0.68, 0.86, 1}
		for i := range 4 {
			a0, a1 := stops[i]*2*math.Pi+0.08, stops[i+1]*2*math.Pi-0.08
			p.FillPath(arcPath(cx, cy, size*0.24, size*0.5, a0, a1), pal[i])
		}
	})
}

// theme is the window's theme, with a darker accent in dark mode so white
// text on the primary button reads at 4.5:1.
func (a *app) theme(c *ui.Context) *ui.Theme {
	t := c.Theme()
	if !t.Dark || t == a.dark {
		return t
	}
	if a.darkBase != t {
		cp := *t
		cp.Accent, cp.AccentHover, cp.AccentPressed = ui.Hex("#2563eb"), ui.Hex("#1d4ed8"), ui.Hex("#1e40af")
		a.darkBase, a.dark = t, &cp
	}
	c.SetTheme(a.dark)
	return a.dark
}

func (a *app) view(c *ui.Context) {
	t := a.theme(c)
	if c.Shortcut(ui.Cmd, ui.KeyUp) {
		a.goUp()
	}
	if a.phase == scanning && c.Shortcut(0, ui.KeyEscape) {
		a.cancelScan()
	}
	if a.errMsg != "" {
		c.Toast(a.errMsg)
		a.lastErr, a.errMsg = a.errMsg, ""
	}
	if a.announce != "" {
		c.Announce(a.announce)
		a.announce = ""
	}
	winBG, _ := surfaces(t)

	ui.Column(c).Fill().Background(winBG).Children(func() {
		a.toolbar(c)
		ui.Divider(c)
		switch {
		case a.phase == scanning:
			a.scanningView(c)
		case a.result != nil:
			a.resultView(c)
		default:
			a.emptyView(c)
		}
	})
}

// toolbar is the app's name and the one or two actions that matter now:
// Cancel while scanning, Rescan and New scan once there's a result. What
// to scan is chosen on the start screen.
func (a *app) toolbar(c *ui.Context) {
	ui.Row(c).Gap(8).Padding(10, 16).AlignItems(ui.Center).MinHeight(52).Children(func() {
		logo(c, 20)
		ui.Text(c, "Disk Scanner").FontWeight(600).SingleLine()
		ui.Spacer(c)
		switch {
		case a.phase == scanning:
			ui.Button(c.Key("cancel"), "Cancel").Tooltip("Stop scanning (Esc)").OnClick(a.cancelScan)
		case a.result != nil:
			ui.Button(c.Key("rescan"), "Rescan").Tooltip("Scan " + tildePath(a.result.Root.Name) + " again").
				OnClick(func() { a.scanPath(a.result.Root.Name) })
			ui.PrimaryButton(c.Key("new"), "New scan").OnClick(a.newScan)
		}
	})
}

// newScan goes back to the start screen to pick something else to scan.
func (a *app) newScan() {
	a.result, a.cur, a.lists, a.sels = nil, nil, nil, nil
	a.phase = idle
	a.errMsg = ""
}

// choose asks for a folder and scans it right away.
func (a *app) choose() {
	if a.pickFolder != nil {
		a.pickFolder(expandHome(a.path), a.scanPath)
	}
}

func (a *app) scanHome() {
	if home, err := os.UserHomeDir(); err == nil {
		a.scanPath(home)
	}
}

func (a *app) emptyView(c *ui.Context) {
	t := c.Theme()
	pal := paletteFor(t)
	ui.Column(c).Grow(1).Center().Gap(28).Padding(32).Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(12).Children(func() {
			logo(c, 72)
			ui.Text(c, "See what takes up space").FontSize(20).FontWeight(600)
		})
		ui.Row(c).Gap(16).Wrap().Justify(ui.Center).AlignItems(ui.Stretch).Children(func() {
			a.choiceCard(c, "home-card", homeIcon, pal[0], "Scan home folder", tildePath(homeDir()), a.scanHome)
			a.choiceCard(c, "disk-card", diskIcon, pal[1], "Scan whole disk", "/", func() { a.scanPath("/") })
			if a.pickFolder != nil {
				a.choiceCard(c, "pick-card", openIcon, pal[2], "Choose a folder…", "", a.choose)
			}
		})
	})
}

func paletteFor(t *ui.Theme) []ui.Color {
	if t.Dark {
		return paletteDark
	}
	return paletteLight
}

func homeDir() string {
	h, _ := os.UserHomeDir()
	return h
}

func (a *app) choiceCard(c *ui.Context, key string, icon *ui.SVG, tint ui.Color, title, sub string, fn func()) {
	t := c.Theme()
	b := ui.ButtonBase(c.Key(key)).Label(title).Width(200).Padding(16).Gap(12).
		Transition(ui.ElementTransition{Duration: 150 * time.Millisecond, Ease: easeCSS, Colors: true})
	card(t, b)
	pressable(b, 0.99)
	if b.Hovered() {
		b.Background(t.Text.Alpha(0.04).Mix(t.Background, 0.5))
	}
	b.Column().AlignItems(ui.Start).Justify(ui.Start).Children(func() {
		ui.Icon(c, icon).FontSize(20).TextColor(tint)
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, title).FontWeight(600)
			if sub != "" {
				ui.Text(c, sub).FontSize(12).TextColor(t.TextMuted).SingleLine().TruncateMiddle().Tooltip(sub)
			}
		})
	}).OnClick(fn)
}

func (a *app) scanningView(c *ui.Context) {
	t := c.Theme()
	p := a.progress
	ui.Column(c).Grow(1).Center().Gap(20).Padding(32).Children(func() {
		spinner := ui.Box(c).Size(112, 112).AccessHidden(true)
		turn := spinner.Loop("spin", 900*time.Millisecond, ui.Linear)
		pal := paletteFor(t)
		spinner.Draw(func(pt *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			pt.FillPath(arcPath(cx, cy, 42, 54, 0, 2*math.Pi), t.Border.Alpha(0.4))
			base := float64(turn) * 2 * math.Pi
			for i, f := range []float64{0.34, 0.2, 0.12} {
				off := base + float64(i)*2.2
				pt.FillPath(arcPath(cx, cy, 42, 54, off, off+f*2*math.Pi), pal[i])
			}
		})
		ui.Column(c).AlignItems(ui.Center).Gap(4).Children(func() {
			ui.Text(c, "Scanning…").FontSize(13).TextColor(t.TextMuted)
			ui.Text(c, humanBytes(p.Bytes)).FontSize(32).FontWeight(600).LetterSpacing(-0.6).FontFeatures("tnum")
			line := plural(p.Files, "file", "files") + " · " + plural(p.Dirs, "folder", "folders")
			if p.Denied > 0 {
				line += " · " + count(p.Denied) + " no access"
			}
			if p.Cloud > 0 {
				line += " · " + count(p.Cloud) + " in iCloud"
			}
			ui.Text(c, line).TextColor(t.TextMuted).FontFeatures("tnum")
		})
		ui.Text(c, tildePath(p.Current)).TextColor(t.TextMuted).FontSize(12).
			SingleLine().TruncateMiddle().MaxWidth(560)
	})
}

// crumbTrail is the breadcrumb path to n. Deep paths keep the root and the
// last three folders, with nil standing for the folders in between.
func crumbTrail(n *scanner.Node) []*scanner.Node {
	anc := n.Ancestors()
	if len(anc) <= 5 {
		return anc
	}
	return append([]*scanner.Node{anc[0], nil}, anc[len(anc)-3:]...)
}

func (a *app) resultView(c *ui.Context) {
	res, cur := a.result, a.cur

	// A finished scan fades in once; keyed on the result, so drilling
	// down never replays it.
	ui.Column(c.Key(res)).Grow(1).Gap(14).Padding(16, 20, 20).
		Transition(ui.ElementTransition{
			Duration: 200 * time.Millisecond, Ease: easeOut,
			Enter: &ui.Motion{Opacity: 0, Y: 4},
		}).Children(func() {
		// Where we are.
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Button(c.Key("back"), "").Label("Back").Tooltip("Back (⌘↑)").
				Disabled(cur.Parent == nil || a.expanding != nil).
				Children(func() { ui.Icon(c, chevronIcon) }).OnClick(a.goUp)

			trail := crumbTrail(cur)
			items := make([]string, len(trail))
			for i, n := range trail {
				switch {
				case n == nil:
					items[i] = "…"
				case i == 0:
					items[i] = tildePath(n.Name)
				default:
					items[i] = n.Name
				}
			}
			if ui.Breadcrumbs(c, items, &a.crumb).Label("Path").Grow(1).Shrink(1).MinWidth(0).Changed() &&
				a.crumb >= 0 && a.crumb < len(trail) && a.expanding == nil {
				to := trail[a.crumb]
				if to == nil { // the collapsed middle: one level above the first shown
					to = trail[a.crumb+1].Parent
				}
				a.show(to)
			}
		})

		if res.Denied > 0 {
			a.deniedNotice(c, res.Denied)
		}

		if clicked := a.ledger(c, cur); clicked != nil {
			a.open(clicked)
		}
	})
}

// ledger shows where cur's space goes: one stacked bar of its biggest
// entries, then every entry as a row of a table. It returns the folder
// opened, if any: clicked, picked from the legend, or chosen with the arrow
// keys and Enter.
func (a *app) ledger(c *ui.Context, cur *scanner.Node) (clicked *scanner.Node) {
	t := c.Theme()
	kids := cur.Children
	pal := paletteFor(t)
	// The bar and its legend show the entries with a color of their own.
	var top []*scanner.Node
	for i, n := range kids {
		if i >= len(pal) || cur.Size == 0 || float64(n.Size)/float64(cur.Size) < 0.005 {
			break
		}
		top = append(top, n)
	}
	// What the bar leaves is one gray segment, so it always adds up.
	var rest scanner.Node
	for _, n := range kids[len(top):] {
		rest.Size += n.Size
		rest.Files++
	}
	rest.Name = plural(rest.Files, "other item", "other items")
	showRest := cur.Size > 0 && float64(rest.Size)/float64(cur.Size) >= 0.005
	gray := t.TextMuted.Alpha(0.45)
	rowColor := func(i int, n *scanner.Node) ui.Color {
		if i < len(top) {
			return colorFor(t, i, n)
		}
		return gray
	}

	ui.Column(c).Grow(1).Shrink(1).MinHeight(0).Gap(16).Children(func() {
		// The summary sits on the window, not in a card.
		ui.Column(c).Gap(10).PaddingX(4).Children(func() {
			ui.Row(c).Gap(10).AlignItems(ui.Baseline).Children(func() {
				ui.Text(c, humanBytes(cur.Size)).FontSize(24).FontWeight(600).LetterSpacing(-0.5).FontFeatures("tnum").
					Tooltip(humanBytes(cur.Apparent) + " apparent size")
				ui.Text(c, plural(cur.Files, "file", "files")+" · "+plural(cur.Dirs, "folder", "folders")).
					TextColor(t.TextMuted).FontFeatures("tnum")
			})
			if cur.Size > 0 {
				ui.Row(c).Height(10).Radius(5).Clip().Background(t.Text.Alpha(0.07)).Gap(2).AccessHidden(true).Children(func() {
					for i, n := range top {
						ui.Box(c).Height(10).WidthPercent(float32(float64(n.Size) / float64(cur.Size) * 100)).
							Background(colorFor(t, i, n))
					}
					if showRest {
						ui.Box(c).Height(10).Grow(1).Background(gray)
					}
				})
			}
			if len(top) > 0 || showRest {
				ui.Row(c).Wrap().GapX(4).GapY(4).MarginX(-6).Children(func() {
					for i, n := range top {
						dot := func() {
							ui.Box(c).Size(8, 8).Radius(4).Background(colorFor(t, i, n))
							ui.Text(c, rowName(n)).FontSize(12).SingleLine().TruncateMiddle().MaxWidth(160)
							ui.Text(c, percent(n.Size, cur.Size)).FontSize(12).TextColor(t.TextMuted).FontFeatures("tnum")
						}
						if !n.IsDir() || n.Denied {
							ui.Row(c).Gap(6).Padding(2, 6).AlignItems(ui.Center).Tooltip(rowName(n)).Children(dot)
							continue
						}
						chip := ui.ButtonBase(c.Key(n)).Label(rowName(n)).Tooltip(rowName(n)).Padding(2, 6).Radius(8).Gap(6)
						pressable(chip, 0.97)
						if chip.Hovered() {
							chip.Background(t.Text.Alpha(0.06))
						}
						chip.Row().AlignItems(ui.Center).Children(dot).OnClick(func() { a.open(n) })
					}
					if showRest {
						ui.Row(c).Gap(6).Padding(2, 6).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(8, 8).Radius(4).Background(gray)
							ui.Text(c, rest.Name).FontSize(12).SingleLine()
							ui.Text(c, percent(rest.Size, cur.Size)).FontSize(12).TextColor(t.TextMuted).FontFeatures("tnum")
						})
					}
				})
			}
		})

		// Every entry, one 44px row each.
		card(t, ui.Column(c)).Grow(1).Shrink(1).MinHeight(0).Clip().Children(func() {
			if a.expanding == cur {
				// Most folders load in a blink: show the spinner only after
				// 250ms, so a fast load doesn't flash it.
				now := c.Now()
				if a.expandingSince.IsZero() {
					a.expandingSince = now
				}
				if wait := 250*time.Millisecond - now.Sub(a.expandingSince); wait > 0 {
					c.After(wait)
					return
				}
				ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
					ui.Spinner(c).Label("Loading")
					ui.Text(c, "Reading "+cur.Name+"…").TextColor(t.TextMuted)
				})
				return
			}

			if a.lists == nil {
				a.lists = map[*scanner.Node]*ui.ListState{}
				a.sels = map[*scanner.Node]*int{}
			}
			ls, sel := a.lists[cur], a.sels[cur]
			if ls == nil {
				ls, sel = &ui.ListState{}, new(int)
				*sel = -1
				a.lists[cur], a.sels[cur] = ls, sel
			}
			ls.Key = func(i int) any { return kids[i] }
			ls.Label = func(i int) string { return rowName(kids[i]) }
			ls.Selected = sel
			ls.RowHeight = 44
			cols := []ui.TableColumn{
				{Title: "Name"},
				{Title: "Items", Width: 96, Align: ui.End},
				{Title: "Size", Width: 84, Align: ui.End},
				{Title: "Share", Width: 128, Align: ui.End},
				{ID: "actions", Width: 44},
			}
			tbl := ui.Table(c.Key(cur), ls, cols, len(kids), func(row, col int) {
				n := kids[row]
				if c := a.cell(c, cur, n, col, rowColor(row, n), *sel == row); c != nil {
					clicked = c
				}
			}).Grow(1).Label("Contents").Dividers(1, t.Border.Alpha(0.6))
			tbl.Children(func() {
				if len(kids) == 0 {
					msg := "This folder is empty"
					if cur.Denied {
						msg = "No access to this folder"
					} else if cur.Cloud {
						msg = "In iCloud only, not on this Mac"
					}
					ui.Text(c, msg).TextColor(t.TextMuted).Padding(16)
				}
			})
			if tbl.Submitted() && *sel >= 0 && *sel < len(kids) && kids[*sel].IsDir() {
				clicked = kids[*sel]
			}
		})
	})
	return clicked
}

// cell builds one column of an entry's row and returns the entry if its
// row was clicked open. On the chosen row, which the table fills with the
// accent, text and marks take the accent's text color.
func (a *app) cell(c *ui.Context, cur, n *scanner.Node, col int, color ui.Color, chosen bool) (clicked *scanner.Node) {
	t := c.Theme()
	text, muted := t.Text, t.TextMuted
	if chosen {
		text, muted, color = t.AccentText, t.AccentText.Alpha(0.8), t.AccentText
	}
	switch col {
	case 0:
		icon := fileIcon
		switch {
		case n.Denied:
			icon = lockIcon
			if !chosen {
				color = t.Warning
			}
		case n.IsDir():
			icon = folderIcon
		case n.Kind == scanner.SmallFiles:
			icon = filesIcon
		}
		r := ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).PaddingStart(4)
		r.Children(func() {
			ui.Icon(c, icon).FontSize(16).TextColor(color)
			name := ui.Text(c, rowName(n)).FontWeight(500).TextColor(text).SingleLine().TruncateMiddle().
				Shrink(1).MinWidth(0).Tooltip(rowName(n))
			if n.Kind == scanner.SmallFiles {
				name.TextColor(muted).Tooltip("Files under " + humanBytes(minFileSize(a.opts)) + " each")
			}
		})
		if n.IsDir() && r.RowClicked() {
			clicked = n
		}
	case 1:
		items := "–"
		switch {
		case n.Denied:
			items = "no access"
		case n.Cloud:
			items = "in iCloud"
		case n.IsDir(), n.Kind == scanner.SmallFiles:
			items = count(n.Items())
		}
		ui.Text(c, items).TextColor(muted).FontFeatures("tnum").SingleLine()
	case 2:
		ui.Text(c, humanBytes(n.Size)).FontWeight(600).TextColor(text).FontFeatures("tnum").SingleLine().
			Tooltip(fmt.Sprintf("%s on disk, %s apparent", humanBytes(n.Size), humanBytes(n.Apparent)))
	case 3:
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			track := t.Text.Alpha(0.07)
			if chosen {
				track = t.AccentText.Alpha(0.25)
			}
			ui.Meter(c, float64(n.Size), 0, float64(max(cur.Size, 1)), &ui.MeterLevels{NormalColor: color}).
				Label("Share of " + rowName(n)).Height(4).Grow(1).MinWidth(0).Background(track)
			ui.Text(c, percent(n.Size, cur.Size)).Width(48).TextAlign(ui.End).FontSize(12).TextColor(muted).FontFeatures("tnum")
		})
	case 4:
		if n.Kind == scanner.SmallFiles {
			return nil
		}
		reveal := ui.ButtonBase(c).Label("Reveal "+n.Name+" in Finder").Tooltip("Reveal in Finder").Size(30, 30).Radius(8).Center()
		pressable(reveal, 0.97)
		if reveal.Hovered() {
			reveal.Background(text.Alpha(0.08))
		}
		reveal.Children(func() { ui.Icon(c, revealIcon).FontSize(15).TextColor(muted) }).OnClick(func() {
			if err := a.reveal(n.Path()); err != nil {
				a.errMsg = "Can't show " + n.Name + " in Finder. Rescan to refresh"
			}
		})
	}
	return clicked
}

func rowName(n *scanner.Node) string {
	if n.Kind == scanner.SmallFiles {
		return plural(n.Files, "smaller file", "smaller files")
	}
	return n.Name
}

func minFileSize(o scanner.Options) int64 {
	if o.MinFileSize > 0 {
		return o.MinFileSize
	}
	return scanner.DefaultMinFileSize
}

func (a *app) deniedNotice(c *ui.Context, denied int64) {
	t := c.Theme()
	ui.Row(c).Gap(12).Padding(10, 14).AlignItems(ui.Center).Radius(8).
		Background(t.Warning.Alpha(0.12)).Children(func() {
		ui.Icon(c, lockIcon).FontSize(16).TextColor(t.Warning)
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, plural(denied, "folder", "folders")+" skipped (no access)").FontWeight(600)
			ui.Text(c, "Grant Full Disk Access to include them, then scan again").FontSize(12).TextColor(t.Text)
		})
		ui.Button(c.Key("fda"), "Open settings").OnClick(func() {
			if err := a.openURL(fullDiskAccessURL); err != nil {
				a.errMsg = err.Error()
			}
		})
	})
}
