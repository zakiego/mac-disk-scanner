package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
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

	// rowHover and ringHover link the list and the chart: the item
	// under the pointer in one lights up in the other.
	rowHover, ringHover *scanner.Node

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
	// onScanned, if set, hears about every finished scan.
	onScanned func(res *scanner.Result, took time.Duration)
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
	started := time.Now()
	go func() {
		res, err := s.Run(ctx, root)
		close(finished)
		took := time.Since(started)
		update(func() {
			a.finishScan(gen, before, res, err)
			if err == nil && a.onScanned != nil {
				a.onScanned(res, took)
			}
		})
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
