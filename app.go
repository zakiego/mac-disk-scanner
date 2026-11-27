package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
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

	folderIcon = ui.MustParseSVG(folderSVG)
	fileIcon   = ui.MustParseSVG(fileSVG)
	filesIcon  = ui.MustParseSVG(filesSVG)
	lockIcon   = ui.MustParseSVG(lockSVG)
)

// fullDiskAccessURL opens System Settings at Privacy & Security > Full Disk
// Access.
const fullDiskAccessURL = "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"

type phase int

const (
	idle phase = iota
	scanning
	done
)

// app is the state the window shows.
type app struct {
	path     string
	phase    phase
	errMsg   string
	progress scanner.Progress
	result   *scanner.Result
	cur      *scanner.Node
	crumb    int
	// lists keeps a list state per folder, so going back returns to
	// where the user was. A list reads its state while it lays out, after
	// the build, so a state is never reset in place.
	lists map[*scanner.Node]*ui.ListState

	cancel    context.CancelFunc
	gen       int // bumps on every scan, so stale results are dropped
	expanding *scanner.Node

	opts scanner.Options
	// tick is how often progress is published while scanning; 0 turns
	// the ticker off.
	tick time.Duration

	// update runs fn on the UI thread and redraws (Window.Update).
	update func(fn func())
	// reveal shows a path in Finder.
	reveal func(path string) error
	// openURL opens a URL with the system.
	openURL func(url string) error
	// pickFolder asks the user for a folder and calls back on the UI
	// thread with the choice. nil hides the Choose button.
	pickFolder func(start string, chosen func(path string))
}

func newApp() *app {
	home, _ := os.UserHomeDir()
	return &app{
		path:    home,
		tick:    100 * time.Millisecond,
		update:  func(fn func()) { fn() },
		reveal:  func(string) error { return nil },
		openURL: func(string) error { return nil },
	}
}

// startScan scans a.path on a goroutine, publishing progress as it goes.
func (a *app) startScan() {
	if a.phase == scanning {
		return
	}
	root := expandHome(a.path)
	if root == "" {
		a.errMsg = "Enter a folder to scan."
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.gen++
	gen := a.gen
	before := a.phase
	if before == scanning {
		before = idle
	}
	a.phase = scanning
	a.errMsg = ""
	a.progress = scanner.Progress{Current: root}

	s := scanner.New(a.opts)
	update, tick := a.update, a.tick
	finished := make(chan struct{})
	if tick > 0 {
		go func() {
			t := time.NewTicker(tick)
			defer t.Stop()
			for {
				select {
				case <-finished:
					return
				case <-t.C:
					p := s.Progress()
					update(func() {
						if a.gen == gen && a.phase == scanning {
							a.progress = p
						}
					})
				}
			}
		}()
	}
	go func() {
		res, err := s.Run(ctx, root)
		close(finished)
		update(func() { a.finishScan(gen, before, res, err) })
	}()
}

func (a *app) finishScan(gen int, before phase, res *scanner.Result, err error) {
	if a.gen != gen {
		return
	}
	if a.cancel != nil {
		a.cancel()
		a.cancel = nil
	}
	switch {
	case errors.Is(err, context.Canceled):
		a.phase = before // keep the previous result, if any
	case err != nil:
		a.phase = before
		a.errMsg = err.Error()
	default:
		a.result = res
		a.lists = nil
		a.phase = done
		a.show(res.Root)
	}
}

func (a *app) cancelScan() {
	if a.cancel != nil {
		a.cancel()
	}
}

// show makes n the folder the list shows.
func (a *app) show(n *scanner.Node) {
	a.cur = n
	a.crumb = len(n.Ancestors()) - 1
	a.errMsg = ""
}

// open drills into a folder, scanning it again first if it was pruned.
func (a *app) open(n *scanner.Node) {
	if !n.IsDir() {
		return
	}
	if n.Denied {
		a.errMsg = fmt.Sprintf("No access to %s. Grant Full Disk Access to read it.", n.Name)
		return
	}
	a.show(n)
	if !n.Pruned || a.expanding != nil {
		return
	}
	a.expanding = n
	gen, update, opts := a.gen, a.update, a.opts
	go func() {
		kids, err := scanner.ScanChildren(context.Background(), n, opts)
		update(func() {
			a.expanding = nil
			if a.gen != gen {
				return
			}
			if err != nil {
				a.errMsg = err.Error()
				return
			}
			scanner.Graft(n, kids)
		})
	}()
}

func (a *app) goUp() {
	if a.cur != nil && a.cur.Parent != nil && a.expanding == nil {
		a.show(a.cur.Parent)
	}
}

func (a *app) scanPath(p string) {
	a.path = p
	a.startScan()
}

func (a *app) view(c *ui.Context) {
	t := c.Theme()
	if c.Shortcut(ui.Cmd, ui.KeyUp) {
		a.goUp()
	}
	if a.phase == scanning && c.Shortcut(0, ui.KeyEscape) {
		a.cancelScan()
	}

	ui.Column(c).Fill().Children(func() {
		a.toolbar(c)
		ui.Divider(c)
		switch {
		case a.phase == scanning:
			a.scanningView(c)
		case a.result != nil:
			a.resultView(c)
		default:
			ui.Column(c).Grow(1).Center().Gap(8).Padding(24).Children(func() {
				ui.Text(c, "See what takes up space").FontSize(20).Bold()
				ui.Text(c, "Pick a folder and press Scan, or scan your home folder or the whole disk.").
					TextColor(t.TextMuted).TextAlign(ui.Center)
				if a.errMsg != "" {
					ui.Text(c, a.errMsg).TextColor(t.Danger)
				}
			})
		}
	})
}

func (a *app) toolbar(c *ui.Context) {
	busy := a.phase == scanning
	ui.Row(c).Gap(8).Padding(12, 16).AlignItems(ui.Center).Children(func() {
		if ui.TextInput(c, &a.path).Placeholder("Folder to scan").Label("Folder to scan").
			Disabled(busy).Grow(1).Submitted() {
			a.startScan()
		}
		if a.pickFolder != nil {
			ui.Button(c.Key("choose"), "Choose…").Disabled(busy).OnClick(func() {
				a.pickFolder(expandHome(a.path), func(p string) { a.path = p })
			})
		}
		ui.Button(c.Key("home"), "Home").Tooltip("Scan your home folder").Disabled(busy).OnClick(func() {
			if home, err := os.UserHomeDir(); err == nil {
				a.scanPath(home)
			}
		})
		ui.Button(c.Key("disk"), "Whole Disk").Tooltip("Scan / (the startup disk)").Disabled(busy).OnClick(func() {
			a.scanPath("/")
		})
		if busy {
			ui.Button(c.Key("cancel"), "Cancel").Width(76).OnClick(a.cancelScan)
		} else {
			ui.PrimaryButton(c.Key("scan"), "Scan").Width(76).OnClick(a.startScan)
		}
	})
}

func (a *app) scanningView(c *ui.Context) {
	t := c.Theme()
	p := a.progress
	ui.Column(c).Grow(1).Center().Gap(12).Padding(32).Children(func() {
		ui.Text(c, "Scanning…").FontSize(20).Bold()
		ui.Progress(c, -1).Label("Scanning").Width(320)
		ui.Text(c, fmt.Sprintf("%s · %s · %s",
			plural(p.Files, "file", "files"), plural(p.Dirs, "folder", "folders"), humanBytes(p.Bytes))).
			FontFeatures("tnum")
		ui.Text(c, tildePath(p.Current)).TextColor(t.TextMuted).FontSize(12).
			SingleLine().TruncateMiddle().MaxWidth(560)
		if p.Denied > 0 {
			ui.Text(c, plural(p.Denied, "folder", "folders")+" skipped so far (no access)").
				TextColor(t.TextMuted).FontSize(12)
		}
	})
}

func (a *app) resultView(c *ui.Context) {
	t := c.Theme()
	res, cur := a.result, a.cur
	anc := cur.Ancestors()

	ui.Column(c).Grow(1).Gap(10).Padding(12, 16).Children(func() {
		// Where we are.
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Button(c.Key("back"), "‹ Back").Label("Back").Tooltip("Up one folder (⌘↑)").
				Disabled(cur.Parent == nil || a.expanding != nil).OnClick(a.goUp)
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

		// What it holds.
		ui.Row(c).Gap(16).AlignItems(ui.Baseline).Wrap().Children(func() {
			ui.Text(c, humanBytes(cur.Size)).FontSize(26).Bold().FontFeatures("tnum")
			ui.Text(c, fmt.Sprintf("on disk · %s apparent · %s · %s",
				humanBytes(cur.Apparent), plural(cur.Files, "file", "files"), plural(cur.Dirs, "folder", "folders"))).
				TextColor(t.TextMuted).FontFeatures("tnum")
		})

		if res.Denied > 0 {
			a.deniedNotice(c, res.Denied)
		}
		if res.OtherVolumes > 0 {
			ui.Text(c, plural(res.OtherVolumes, "other volume", "other volumes")+" not scanned (mount points are skipped).").
				FontSize(12).TextColor(t.TextMuted)
		}
		if a.errMsg != "" {
			ui.Text(c, a.errMsg).TextColor(t.Danger)
		}

		a.childList(c, cur)
	})
}

func (a *app) deniedNotice(c *ui.Context, denied int64) {
	t := c.Theme()
	ui.Row(c).Gap(10).Padding(10, 12).AlignItems(ui.Center).Radius(8).
		Background(t.Surface).Border(1, t.Border).Children(func() {
		ui.Icon(c, lockIcon).TextColor(t.Warning)
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, plural(denied, "folder", "folders")+" skipped (no access)").Bold()
			ui.Text(c, "macOS protects some folders (Mail, Messages, Safari, other apps' data). "+
				"To include them, add Disk Scanner under System Settings › Privacy & Security › Full Disk Access, then scan again.").
				FontSize(12).TextColor(t.TextMuted)
		})
		ui.Button(c.Key("fda"), "Open Settings").OnClick(func() {
			if err := a.openURL(fullDiskAccessURL); err != nil {
				a.errMsg = err.Error()
			}
		})
	})
}

func (a *app) childList(c *ui.Context, cur *scanner.Node) {
	t := c.Theme()
	kids := cur.Children
	if a.expanding == cur {
		ui.Row(c).Grow(1).Center().Gap(8).Children(func() {
			ui.Spinner(c).Label("Loading")
			ui.Text(c, "Reading "+cur.Name+"…").TextColor(t.TextMuted)
		})
		return
	}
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
	// Open a clicked folder once this list is built.
	var clicked *scanner.Node
	defer func() {
		if clicked != nil {
			a.open(clicked)
		}
	}()
	ui.List(c.Key(cur), ls, len(kids), func(i int) {
		n := kids[i]
		row := ui.Row(c).Gap(10).Padding(6, 8).AlignItems(ui.Center).FillWidth().Radius(6)
		row.Children(func() { a.row(c, cur, n) })
		if n.IsDir() && row.RowClicked() {
			clicked = n
		}
	}).Grow(1).Label("Contents").Border(1, t.Border).Radius(8).Children(func() {
		if len(kids) == 0 {
			msg := "This folder is empty."
			if cur.Denied {
				msg = "No access to this folder."
			}
			ui.Text(c, msg).TextColor(t.TextMuted).Padding(12)
		}
	})
}

func rowName(n *scanner.Node) string {
	if n.Kind == scanner.SmallFiles {
		return plural(n.Files, "smaller file", "smaller files")
	}
	return n.Name
}

func (a *app) row(c *ui.Context, cur, n *scanner.Node) {
	t := c.Theme()
	icon, color := fileIcon, t.TextMuted
	switch {
	case n.Denied:
		icon, color = lockIcon, t.Warning
	case n.IsDir():
		icon, color = folderIcon, t.Accent
	case n.Kind == scanner.SmallFiles:
		icon = filesIcon
	}
	ui.Icon(c, icon).TextColor(color).FontSize(16)

	name := ui.Text(c, rowName(n)).SingleLine().TruncateMiddle().Grow(1).Shrink(1).MinWidth(80)
	if n.Kind == scanner.SmallFiles {
		name.TextColor(t.TextMuted)
	}

	share := 0.0
	if cur.Size > 0 {
		share = float64(n.Size) / float64(cur.Size)
	}
	ui.Box(c).Width(120).Height(6).Radius(3).Background(t.Border).Children(func() {
		ui.Box(c).Height(6).Radius(3).WidthPercent(float32(share * 100)).Background(t.Accent)
	})
	ui.Text(c, percent(n.Size, cur.Size)).Width(52).TextAlign(ui.End).FontFeatures("tnum").TextColor(t.TextMuted)
	ui.Text(c, humanBytes(n.Size)).Width(72).TextAlign(ui.End).FontFeatures("tnum").Tooltip(
		fmt.Sprintf("%s on disk, %s apparent", humanBytes(n.Size), humanBytes(n.Apparent)))

	var items string
	switch {
	case n.Denied:
		items = "no access"
	case n.IsDir():
		items = plural(n.Items(), "item", "items")
	case n.Kind == scanner.SmallFiles:
		items = "under " + humanBytes(minFileSize(a.opts))
	}
	ui.Text(c, items).Width(96).TextAlign(ui.End).FontSize(12).FontFeatures("tnum").TextColor(t.TextMuted)

	if n.Kind == scanner.SmallFiles {
		ui.Box(c).Width(72) // keeps the columns lined up
		return
	}
	ui.Button(c, "Reveal").Label("Reveal "+n.Name+" in Finder").Tooltip("Show in Finder").Width(72).OnClick(func() {
		if err := a.reveal(n.Path()); err != nil {
			a.errMsg = "Could not reveal " + n.Name + ": " + err.Error()
		}
	})
}

func minFileSize(o scanner.Options) int64 {
	if o.MinFileSize > 0 {
		return o.MinFileSize
	}
	return scanner.DefaultMinFileSize
}
