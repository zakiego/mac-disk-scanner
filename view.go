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

const chartSize = 248

// surfaces are the two background levels: the window, and the cards on it.
func surfaces(t *ui.Theme) (window, card ui.Color) {
	if t.Dark {
		return t.Background, t.Background.Mix(t.Text, 0.06)
	}
	return t.Background.Mix(t.Text, 0.035), t.Background
}

// card styles e as a raised panel.
func card(t *ui.Theme, e ui.Element) ui.Element {
	_, bg := surfaces(t)
	shadow := ui.RGBA(0, 0, 0, 0.06)
	if t.Dark {
		shadow = ui.RGBA(0, 0, 0, 0.35)
	}
	return e.Background(bg).Radius(14).Border(1, t.Border.Alpha(0.7)).
		Shadow(0, 1, 2, 0, shadow).Shadow(0, 8, 24, -8, shadow)
}

// logo is the app's mark: a small two-tone ring.
func logo(c *ui.Context, size float32) {
	t := c.Theme()
	ui.Box(c).Size(size, size).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		pal := paletteLight
		if t.Dark {
			pal = paletteDark
		}
		stops := []float64{0, 0.42, 0.68, 0.86, 1}
		for i := range 4 {
			a0, a1 := stops[i]*2*math.Pi+0.08, stops[i+1]*2*math.Pi-0.08
			p.FillPath(arcPath(cx, cy, size*0.24, size*0.5, a0, a1), pal[i])
		}
	})
}

func (a *app) view(c *ui.Context) {
	t := c.Theme()
	if c.Shortcut(ui.Cmd, ui.KeyUp) {
		a.goUp()
	}
	if a.phase == scanning && c.Shortcut(0, ui.KeyEscape) {
		a.cancelScan()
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

func (a *app) toolbar(c *ui.Context) {
	t := c.Theme()
	_, cardBG := surfaces(t)
	busy := a.phase == scanning
	ui.Row(c).Gap(8).Padding(10, 16).AlignItems(ui.Center).Background(cardBG).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).MarginEnd(8).Children(func() {
			logo(c, 22)
			ui.Text(c, "Disk Scanner").FontWeight(650).SingleLine()
		})
		if ui.TextInput(c, &a.path).Placeholder("Folder to scan").Label("Folder to scan").
			Disabled(busy).Grow(1).MinWidth(160).Submitted() {
			a.startScan()
		}
		if a.pickFolder != nil {
			ui.Button(c.Key("choose"), "Choose…").Disabled(busy).OnClick(a.choose)
		}
		ui.Button(c.Key("home"), "").Label("Home").Tooltip("Scan your home folder").Disabled(busy).
			Children(func() {
				ui.Icon(c, homeIcon)
				ui.Text(c, "Home").SingleLine()
			}).OnClick(a.scanHome)
		ui.Button(c.Key("disk"), "").Label("Whole Disk").Tooltip("Scan / (the startup disk)").Disabled(busy).
			Children(func() {
				ui.Icon(c, diskIcon)
				ui.Text(c, "Whole Disk").SingleLine()
			}).OnClick(func() { a.scanPath("/") })
		if busy {
			ui.Button(c.Key("cancel"), "Cancel").Width(80).OnClick(a.cancelScan)
		} else {
			ui.PrimaryButton(c.Key("scan"), "Scan").Width(80).OnClick(a.startScan)
		}
	})
}

func (a *app) choose() {
	if a.pickFolder != nil {
		a.pickFolder(expandHome(a.path), func(p string) { a.path = p })
	}
}

func (a *app) scanHome() {
	if home, err := os.UserHomeDir(); err == nil {
		a.scanPath(home)
	}
}

func (a *app) emptyView(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Grow(1).Center().Gap(28).Padding(32).Children(func() {
		ui.Column(c).AlignItems(ui.Center).Gap(14).Children(func() {
			logo(c, 96)
			ui.Text(c, "See what takes up space").FontSize(28).FontWeight(700)
			ui.Text(c, "Scan a folder to get a map of everything in it, biggest first. Nothing is ever deleted.").
				TextColor(t.TextMuted).TextAlign(ui.Center).MaxWidth(440)
		})
		ui.Row(c).Gap(14).Wrap().Justify(ui.Center).Children(func() {
			a.choiceCard(c, "home-card", homeIcon, paletteFor(t)[0], "Scan Home Folder", tildePath(homeDir())+"  ·  your files and app data", a.scanHome)
			a.choiceCard(c, "disk-card", diskIcon, paletteFor(t)[1], "Scan Whole Disk", "/  ·  everything on the startup disk", func() { a.scanPath("/") })
			if a.pickFolder != nil {
				a.choiceCard(c, "pick-card", openIcon, paletteFor(t)[5], "Choose a Folder…", "Any folder or drive", a.choose)
			}
		})
		if a.errMsg != "" {
			ui.Text(c, a.errMsg).TextColor(t.Danger)
		}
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
	b := ui.ButtonBase(c.Key(key)).Label(title).Width(220).Padding(18).Gap(12).
		Transition(ui.ElementTransition{Duration: 160 * time.Millisecond, Shadows: true, Colors: true})
	card(t, b)
	if b.Hovered() {
		b.Border(1, tint.Alpha(0.6)).Translate(0, -2)
	}
	b.Column().AlignItems(ui.Start).Children(func() {
		ui.Box(c).Size(40, 40).Radius(10).Background(tint.Alpha(0.14)).Center().Children(func() {
			ui.Icon(c, icon).FontSize(20).TextColor(tint)
		})
		ui.Column(c).Gap(4).Children(func() {
			ui.Text(c, title).FontWeight(600)
			ui.Text(c, sub).FontSize(12).TextColor(t.TextMuted).SingleLine().TruncateMiddle()
		})
	}).OnClick(fn)
}

func (a *app) scanningView(c *ui.Context) {
	t := c.Theme()
	p := a.progress
	ui.Column(c).Grow(1).Center().Gap(22).Padding(32).Children(func() {
		spinner := ui.Box(c).Size(120, 120).AccessHidden(true)
		turn := spinner.Loop("spin", 1400*time.Millisecond, ui.Linear)
		pal := paletteFor(t)
		spinner.Draw(func(pt *ui.Painter, r ui.Rect) {
			cx, cy := r.X+r.W/2, r.Y+r.H/2
			pt.FillPath(arcPath(cx, cy, 44, 58, 0, 2*math.Pi), t.Border.Alpha(0.4))
			base := float64(turn) * 2 * math.Pi
			for i, f := range []float64{0.34, 0.2, 0.12} {
				off := base + float64(i)*2.2
				pt.FillPath(arcPath(cx, cy, 44, 58, off, off+f*2*math.Pi), pal[i])
			}
		})
		ui.Column(c).AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Text(c, "Scanning…").FontSize(14).FontWeight(600).TextColor(t.TextMuted)
			ui.Text(c, humanBytes(p.Bytes)).FontSize(34).FontWeight(700).FontFeatures("tnum")
		})
		ui.Row(c).Gap(10).Children(func() {
			statChip(c, "Files", count(p.Files))
			statChip(c, "Folders", count(p.Dirs))
			if p.Denied > 0 {
				statChip(c, "No access", count(p.Denied))
			}
		})
		ui.Text(c, tildePath(p.Current)).TextColor(t.TextMuted).FontSize(12).
			SingleLine().TruncateMiddle().MaxWidth(560)
	})
}

func statChip(c *ui.Context, label, value string) {
	t := c.Theme()
	card(t, ui.Column(c)).Radius(10).Padding(8, 14).AlignItems(ui.Center).MinWidth(96).Gap(2).Children(func() {
		ui.Text(c, value).FontWeight(650).FontFeatures("tnum")
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
	})
}

func (a *app) resultView(c *ui.Context) {
	t := c.Theme()
	res, cur := a.result, a.cur
	anc := cur.Ancestors()

	ui.Column(c).Grow(1).Gap(14).Padding(16, 20, 20).Children(func() {
		// Where we are.
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			back := ui.ButtonBase(c.Key("back")).Label("Back").Tooltip("Up one folder (⌘↑)").
				Size(30, 30).Radius(15).Center().Disabled(cur.Parent == nil || a.expanding != nil)
			card(t, back).Radius(15)
			if back.Hovered() && cur.Parent != nil {
				back.Background(t.SurfaceHover)
			}
			back.Children(func() { ui.Icon(c, chevronIcon).FontSize(14) }).OnClick(a.goUp)

			items := make([]string, len(anc))
			for i, n := range anc {
				items[i] = n.Name
			}
			items[0] = tildePath(items[0])
			if ui.Breadcrumbs(c, items, &a.crumb).Label("Path").Grow(1).Changed() &&
				a.crumb >= 0 && a.crumb < len(anc) && a.expanding == nil {
				a.show(anc[a.crumb])
			}
		})

		if res.Denied > 0 {
			a.deniedNotice(c, res.Denied)
		}
		if a.errMsg != "" {
			ui.Text(c, a.errMsg).TextColor(t.Danger)
		}

		// The list is built first so the chart, laid out to its left,
		// sees which row is hovered in the same pass.
		var clicked *scanner.Node
		ui.Row(c).Grow(1).Gap(16).AlignItems(ui.Stretch).Reverse().Children(func() {
			if n := a.childList(c, cur); n != nil {
				clicked = n
			}
			card(t, ui.Column(c)).Width(chartSize + 40).Padding(20).Gap(16).AlignItems(ui.Center).Children(func() {
				n, hov := a.sunburst(c, cur, chartSize, a.rowHover)
				a.ringHover = hov
				if n != nil {
					clicked = n
				}
				ui.Grid(c).Columns(2).Gap(8).FillWidth().Children(func() {
					stat(c, "On disk", humanBytes(cur.Size))
					stat(c, "Apparent", humanBytes(cur.Apparent))
					stat(c, "Files", count(cur.Files))
					stat(c, "Folders", count(cur.Dirs))
				})
				if res.OtherVolumes > 0 {
					ui.Text(c, plural(res.OtherVolumes, "other volume", "other volumes")+" not scanned").
						FontSize(11).TextColor(t.TextMuted)
				}
			})
		})
		if clicked != nil {
			a.open(clicked)
		}
	})
}

func stat(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Column(c).Gap(2).Padding(8, 10).Radius(8).Background(t.Text.Alpha(0.04)).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted)
		ui.Text(c, value).FontWeight(650).FontFeatures("tnum").SingleLine()
	})
}

func (a *app) deniedNotice(c *ui.Context, denied int64) {
	t := c.Theme()
	ui.Row(c).Gap(12).Padding(10, 14).AlignItems(ui.Center).Radius(12).
		Background(t.Warning.Alpha(0.10)).Border(1, t.Warning.Alpha(0.35)).Children(func() {
		ui.Box(c).Size(30, 30).Radius(8).Background(t.Warning.Alpha(0.18)).Center().Children(func() {
			ui.Icon(c, lockIcon).TextColor(t.Warning)
		})
		ui.Column(c).Grow(1).Shrink(1).Gap(2).Children(func() {
			ui.Text(c, plural(denied, "folder", "folders")+" skipped (no access)").FontWeight(600)
			ui.Text(c, "macOS protects some folders (Mail, Messages, Safari, other apps' data). "+
				"Add Disk Scanner under System Settings › Privacy & Security › Full Disk Access, then scan again.").
				FontSize(12).TextColor(t.TextMuted)
		})
		ui.Button(c.Key("fda"), "Open Settings").OnClick(func() {
			if err := a.openURL(fullDiskAccessURL); err != nil {
				a.errMsg = err.Error()
			}
		})
	})
}

// childList shows cur's children and returns the folder clicked, if any.
func (a *app) childList(c *ui.Context, cur *scanner.Node) (clicked *scanner.Node) {
	t := c.Theme()
	kids := cur.Children
	a.rowHover = nil
	list := card(t, ui.Column(c)).Grow(1).Shrink(1).MinWidth(0).Clip()
	list.Children(func() {
		if a.expanding == cur {
			ui.Column(c).Grow(1).Center().Gap(10).Children(func() {
				ui.Spinner(c).Label("Loading")
				ui.Text(c, "Reading "+cur.Name+"…").TextColor(t.TextMuted)
			})
			return
		}
		// Header.
		ui.Row(c).Padding(12, 16, 8).Gap(8).AlignItems(ui.Baseline).Children(func() {
			ui.Text(c, "Contents").FontWeight(650)
			ui.Text(c, plural(int64(len(kids)), "entry", "entries")).FontSize(12).TextColor(t.TextMuted)
		})

		if a.lists == nil {
			a.lists = map[*scanner.Node]*ui.ListState{}
		}
		ls := a.lists[cur]
		if ls == nil {
			ls = &ui.ListState{}
			a.lists[cur] = ls
		}
		ls.Key = func(i int) any { return kids[i] }
		ls.Label = func(i int) string { return rowName(kids[i]) }
		ui.List(c.Key(cur), ls, len(kids)).Grow(1).Padding(0, 8, 8).Gap(2).Label("Contents").
			Rows(func(row ui.ListRow) {
				rc := row.Context
				n := kids[row.Index]
				col := colorFor(t, row.Index, n)
				hovered := row.Hovered()
				if hovered {
					a.rowHover = n
				}
				r := ui.Row(rc).Gap(12).Padding(8, 10).AlignItems(ui.Center).Radius(10)
				r.Draw(func(p *ui.Painter, b ui.Rect) {
					if hovered || (a.ringHover != nil && a.ringHover == n) {
						p.Fill(b, col.Alpha(0.10), 10)
					}
				})
				r.Children(func() { a.row(rc, cur, n, col) })
				if n.IsDir() && r.RowClicked() {
					clicked = n
				}
			}).Children(func() {
			if len(kids) == 0 {
				msg := "This folder is empty."
				if cur.Denied {
					msg = "No access to this folder."
				}
				ui.Text(c, msg).TextColor(t.TextMuted).Padding(12)
			}
		})
	})
	return clicked
}

func rowName(n *scanner.Node) string {
	if n.Kind == scanner.SmallFiles {
		return plural(n.Files, "smaller file", "smaller files")
	}
	return n.Name
}

func (a *app) row(c *ui.Context, cur, n *scanner.Node, col ui.Color) {
	t := c.Theme()
	icon := fileIcon
	switch {
	case n.Denied:
		icon, col = lockIcon, t.Warning
	case n.IsDir():
		icon = folderIcon
	case n.Kind == scanner.SmallFiles:
		icon = filesIcon
	}
	ui.Box(c).Size(34, 34).Radius(9).Background(col.Alpha(0.15)).Center().Children(func() {
		ui.Icon(c, icon).FontSize(17).TextColor(col)
	})

	share := 0.0
	if cur.Size > 0 {
		share = float64(n.Size) / float64(cur.Size)
	}
	ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(6).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Baseline).Children(func() {
			name := ui.Text(c, rowName(n)).FontWeight(500).SingleLine().TruncateMiddle().Shrink(1).MinWidth(0)
			if n.Kind == scanner.SmallFiles {
				name.TextColor(t.TextMuted)
			}
			var detail string
			switch {
			case n.Denied:
				detail = "no access"
			case n.IsDir():
				detail = plural(n.Items(), "item", "items")
			case n.Kind == scanner.SmallFiles:
				detail = "each under " + humanBytes(minFileSize(a.opts))
			}
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(t.TextMuted).SingleLine().FontFeatures("tnum")
			}
		})
		ui.Box(c).Height(5).Radius(3).Background(t.Text.Alpha(0.07)).Children(func() {
			ui.Box(c).Height(5).Radius(3).WidthPercent(float32(max(share*100, 0.6))).
				Gradient(col.Alpha(0.55), col, 90)
		})
	})

	ui.Column(c).Width(76).AlignItems(ui.End).Gap(2).Children(func() {
		ui.Text(c, humanBytes(n.Size)).FontWeight(600).FontFeatures("tnum").SingleLine().
			Tooltip(fmt.Sprintf("%s on disk, %s apparent", humanBytes(n.Size), humanBytes(n.Apparent)))
		ui.Text(c, percent(n.Size, cur.Size)).FontSize(12).TextColor(t.TextMuted).FontFeatures("tnum")
	})

	if n.Kind == scanner.SmallFiles {
		ui.Box(c).Size(30, 30)
		ui.Box(c).Width(12)
		return
	}
	reveal := ui.ButtonBase(c).Label("Reveal "+n.Name+" in Finder").Tooltip("Show in Finder").
		Size(30, 30).Radius(8).Center()
	if reveal.Hovered() {
		reveal.Background(t.Text.Alpha(0.08))
	}
	reveal.Children(func() {
		ui.Icon(c, revealIcon).FontSize(15).TextColor(t.TextMuted)
	}).OnClick(func() {
		if err := a.reveal(n.Path()); err != nil {
			a.errMsg = "Could not reveal " + n.Name + ": " + err.Error()
		}
	})
	chev := ui.Box(c).Width(12)
	if n.IsDir() && !n.Denied {
		chev.Children(func() {
			ui.Icon(c, chevronIcon).FontSize(12).TextColor(t.TextMuted).Rotate(180)
		})
	}
}

func minFileSize(o scanner.Options) int64 {
	if o.MinFileSize > 0 {
		return o.MinFileSize
	}
	return scanner.DefaultMinFileSize
}
