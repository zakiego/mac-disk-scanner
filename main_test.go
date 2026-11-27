package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
)

// testApp runs the real scan goroutines, but queues their UI updates so
// the test applies them on its own goroutine, as Window.Update would on
// the main thread.
type testApp struct {
	*app
	t        *testing.T
	tt       *ui.Tester
	updates  chan func()
	revealed []string
	opened   []string
}

func newTestApp(t *testing.T, root string) *testApp {
	ta := &testApp{app: newApp(), t: t, updates: make(chan func(), 1024)}
	ta.path = root
	ta.update = func(fn func()) { ta.updates <- fn }
	ta.reveal = func(p string) error { ta.revealed = append(ta.revealed, p); return nil }
	ta.openURL = func(u string) error { ta.opened = append(ta.opened, u); return nil }
	// The folder picker "chooses" whatever ta.path holds.
	ta.pickFolder = func(_ string, chosen func(string)) { chosen(ta.path) }
	ta.tt = ui.NewTester(ta.view, 1040, 700)
	return ta
}

// settle applies queued updates until no scan or folder load is running.
func (ta *testApp) settle() {
	ta.t.Helper()
	deadline := time.After(10 * time.Second)
	for ta.phase == scanning || ta.expanding != nil {
		select {
		case fn := <-ta.updates:
			fn()
		case <-deadline:
			ta.t.Fatal("scan did not finish")
		}
	}
	for {
		select {
		case fn := <-ta.updates:
			fn()
			continue
		default:
		}
		break
	}
	ta.tt.Frame()
}

func (ta *testApp) click(label string) {
	ta.t.Helper()
	if err := ta.tt.Click(label); err != nil {
		ta.t.Fatalf("click %q: %v; texts %q", label, err, ta.tt.Texts())
	}
}

func (ta *testApp) want(texts ...string) {
	ta.t.Helper()
	for _, s := range texts {
		if !ta.tt.HasText(s) {
			ta.t.Errorf("missing %q; texts %q", s, ta.tt.Texts())
		}
	}
}

func writeFile(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// tree builds:
//
//	Documents/report.bin   3 MB
//	Documents/notes/a.bin  1.5 MB
//	Pictures/photo.bin     2 MB
//	tiny/x.txt, tiny/y.txt (pruned: under 1 MiB)
//	readme.txt             (a smaller file)
func tree(t *testing.T) string {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "Documents", "report.bin"), 3<<20)
	writeFile(t, filepath.Join(root, "Documents", "notes", "a.bin"), 3<<19)
	writeFile(t, filepath.Join(root, "Pictures", "photo.bin"), 2<<20)
	writeFile(t, filepath.Join(root, "tiny", "x.txt"), 10)
	writeFile(t, filepath.Join(root, "tiny", "y.txt"), 10)
	writeFile(t, filepath.Join(root, "readme.txt"), 100)
	return root
}

func TestEmptyState(t *testing.T) {
	ta := newTestApp(t, t.TempDir())
	ta.want("Disk Scanner", "See what takes up space", "Scan home folder", "Scan whole disk", "Choose a folder…")
	if ta.tt.HasText("Rescan") || ta.tt.HasText("Cancel") {
		t.Errorf("top bar shows actions before any scan: %q", ta.tt.Texts())
	}
}

func TestScanDrillDownAndBack(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	if ta.phase != scanning || !ta.tt.HasText("Scanning…") {
		t.Fatalf("phase %v after Scan; texts %q", ta.phase, ta.tt.Texts())
	}
	ta.settle()
	if ta.phase != done || ta.cur != ta.result.Root {
		t.Fatalf("phase %v, cur %v", ta.phase, ta.cur)
	}
	ta.want("Documents", "Pictures", "tiny", "1 smaller file", "6 files · 4 folders")
	if ta.cur.Files != 6 || ta.cur.Dirs != 4 {
		t.Errorf("root files %d dirs %d, want 6 and 4", ta.cur.Files, ta.cur.Dirs)
	}

	// Largest first.
	if kids := ta.cur.Children; kids[0].Name != "Documents" || kids[1].Name != "Pictures" {
		t.Errorf("order %q, %q", kids[0].Name, kids[1].Name)
	}

	// Drill down.
	ta.click("Documents")
	ta.tt.Frame()
	if ta.cur.Name != "Documents" {
		t.Fatalf("cur %q after clicking Documents", ta.cur.Name)
	}
	ta.want("report.bin", "notes")
	if ta.tt.HasText("Pictures") {
		t.Error("still showing the root's children")
	}

	ta.click("notes")
	ta.tt.Frame()
	ta.want("a.bin")
	if got := len(ta.cur.Ancestors()); got != 3 {
		t.Errorf("depth %d, want 3", got)
	}

	// Back goes up one level.
	ta.click("Back")
	ta.tt.Frame()
	if ta.cur.Name != "Documents" {
		t.Fatalf("cur %q after Back", ta.cur.Name)
	}
	ta.click("Back")
	ta.tt.Frame()
	if ta.cur != ta.result.Root {
		t.Fatalf("cur %q after second Back", ta.cur.Name)
	}
	ta.want("Pictures")
}

func TestBreadcrumbJumpsUp(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.settle()
	ta.click("Documents")
	ta.tt.Frame()
	ta.click("notes")
	ta.tt.Frame()

	root := tildePath(ta.result.Root.Name)
	ta.click(root)
	ta.tt.Frame()
	ta.tt.Frame()
	if ta.cur != ta.result.Root {
		t.Fatalf("cur %q after clicking the root crumb %q", ta.cur.Name, root)
	}
}

func TestPrunedFolderLoadsOnOpen(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.settle()
	tiny := ta.cur.Child("tiny")
	if tiny == nil || !tiny.Pruned {
		t.Fatalf("tiny %+v, want pruned", tiny)
	}
	ta.click("tiny")
	ta.tt.Frame()
	if ta.expanding != tiny {
		t.Fatalf("not loading tiny")
	}
	ta.settle()
	if tiny.Pruned {
		t.Fatal("tiny still pruned")
	}
	ta.want("2 smaller files")
}

func TestRevealInFinder(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.settle()
	ta.click("Documents")
	ta.tt.Frame()
	ta.click("Reveal report.bin in Finder")
	want := filepath.Join(ta.result.Root.Name, "Documents", "report.bin")
	if len(ta.revealed) != 1 || ta.revealed[0] != want {
		t.Errorf("revealed %q, want %q", ta.revealed, want)
	}
	if ta.cur.Name != "Documents" {
		t.Errorf("Reveal navigated to %q", ta.cur.Name)
	}
}

func TestDeniedFoldersAreReported(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := tree(t)
	locked := filepath.Join(root, "Locked")
	writeFile(t, filepath.Join(locked, "secret.bin"), 10)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	ta := newTestApp(t, root)
	ta.click("Choose a folder…")
	ta.settle()
	ta.want("1 folder skipped (no access)", "no access")
	ta.click("Open settings")
	if len(ta.opened) != 1 || ta.opened[0] != fullDiskAccessURL {
		t.Errorf("opened %q", ta.opened)
	}
	// Opening it explains instead of drilling in.
	ta.click("Locked")
	ta.tt.Frame()
	if ta.cur != ta.result.Root {
		t.Errorf("drilled into a folder without access")
	}
	ta.want("No access to Locked. Grant Full Disk Access to read it.")
}

func TestCancelEndsScan(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.want("Cancel")
	ta.click("Cancel")
	ta.settle()
	if ta.phase == scanning {
		t.Fatal("still scanning after Cancel")
	}
	// A tiny tree can finish before Cancel lands; either way the scan ended.
	if ta.result == nil {
		ta.want("Scan home folder")
	} else {
		ta.want("Rescan")
	}
}

func TestCancelLeavesScanningRightAway(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.want("Cancel")
	ta.click("Cancel")
	// No update from the scan goroutine has run yet: a folder read stuck
	// in iCloud must not keep the scanning screen up.
	if ta.phase == scanning {
		t.Fatal("still scanning right after Cancel")
	}
	ta.want("Scan home folder")
	// Let the canceled scan report back; its result must be dropped.
	for wait := time.After(300 * time.Millisecond); ; {
		select {
		case fn := <-ta.updates:
			fn()
			continue
		case <-wait:
		}
		break
	}
	if ta.result != nil || ta.phase != idle {
		t.Fatalf("canceled scan still landed: phase %v, result %v", ta.phase, ta.result)
	}
}

func TestBadPathShowsError(t *testing.T) {
	ta := newTestApp(t, filepath.Join(t.TempDir(), "missing"))
	ta.click("Choose a folder…")
	ta.settle()
	if ta.phase != idle || ta.lastErr == "" {
		t.Fatalf("phase %v, err %q", ta.phase, ta.lastErr)
	}
}

func TestFormat(t *testing.T) {
	for _, c := range []struct {
		n    int64
		want string
	}{{0, "0 B"}, {999, "999 B"}, {1000, "1.0 KB"}, {1_500_000, "1.5 MB"}, {123_400_000_000, "123 GB"}, {2_000_000_000_000, "2.0 TB"}} {
		if got := humanBytes(c.n); got != c.want {
			t.Errorf("humanBytes(%d) = %q, want %q", c.n, got, c.want)
		}
	}
	if got := count(1234567); got != "1,234,567" {
		t.Errorf("count = %q", got)
	}
	if got := percent(1, 10000); got != "<0.1%" {
		t.Errorf("percent = %q", got)
	}
	if got := percent(1, 4); got != "25.0%" {
		t.Errorf("percent = %q", got)
	}
}

func TestLaunchPath(t *testing.T) {
	if got := launchPath([]string{"-psn_0_1234", "/tmp"}); got != "/tmp" {
		t.Errorf("launchPath = %q", got)
	}
	if got := launchPath(nil); got != "" {
		t.Errorf("launchPath(nil) = %q", got)
	}
}

// TestScreenshot renders the result screen for a real folder to a PNG,
// for the README: SCREENSHOT=out.png SCREENSHOT_ROOT=~/Code go test -run Screenshot
func TestScreenshot(t *testing.T) {
	out := os.Getenv("SCREENSHOT")
	if out == "" {
		t.Skip("set SCREENSHOT to a PNG path")
	}
	root := expandHome(os.Getenv("SCREENSHOT_ROOT"))
	if root == "" {
		root = tree(t)
	}
	ta := newTestApp(t, root)
	ta.tt.SetSize(1040, 700)
	ta.tt.SetScale(2)
	if os.Getenv("SCREENSHOT_DARK") != "" {
		ta.tt.SetDark(true)
	}
	if w, h := os.Getenv("SCREENSHOT_W"), os.Getenv("SCREENSHOT_H"); w != "" && h != "" {
		var ww, hh int
		fmt.Sscan(w, &ww)
		fmt.Sscan(h, &hh)
		ta.tt.SetSize(ww, hh)
	}
	show := func(res *scanner.Result, cur *scanner.Node) {
		ta.result, ta.phase = res, done
		ta.show(cur)
	}
	switch os.Getenv("SCREENSHOT_STATE") {
	case "worst":
		r := worstResult()
		show(r, r.Root)
	case "deep":
		r, leaf := deepResult()
		show(r, leaf)
	case "one":
		r := oneResult()
		show(r, r.Root)
	case "emptydir":
		r := emptyResult()
		show(r, r.Root)
	case "huge":
		r := hugeResult()
		show(r, r.Root)
	case "worstscan":
		ta.phase = scanning
		ta.progress = scanner.Progress{Files: 12_345_678, Dirs: 1_284_912, Bytes: 4_812_345_678_901, Denied: 12_345,
			Current: "/Users/aleksandra/Library/Containers/com.microsoft.teams2/Data/Library/Application Support/Microsoft/MSTeams/EBWebView/Default/Service Worker/CacheStorage/a4f1c0e9b7d2e8f36c1b0a9d8e7f6c5b4a3d2e1f0/index.txt"}
	case "empty":
	case "scanning":
		ta.phase = scanning
		ta.progress = scanner.Progress{Files: 412_337, Dirs: 61_204, Bytes: 48_210_000_000, Current: root + "/Library/Caches/com.apple.Safari/WebKitCache"}
	default:
		ta.click("Choose a folder…")
		ta.settle()
	}
	if os.Getenv("SCREENSHOT_SELECT") != "" {
		for i := 0; i < 12 && !ta.tt.Focused("Contents"); i++ {
			ta.tt.Key(0, ui.KeyTab)
		}
		ta.tt.Key(0, ui.KeyDown)
		ta.tt.Key(0, ui.KeyDown)
	}
	ta.tt.Move(1, 1) // no hover left over from the click
	ta.tt.Frame()
	ta.tt.Advance(time.Second) // let entrances finish
	f, err := os.Create(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, ta.tt.Image()); err != nil {
		t.Fatal(err)
	}
}

func TestHomeCardScansHome(t *testing.T) {
	ta := newTestApp(t, t.TempDir())
	home, _ := os.UserHomeDir()
	ta.app.opts.Concurrency = 1
	ta.click("Scan home folder")
	if ta.path != home || ta.phase != scanning {
		t.Errorf("path %q phase %v after Scan Home Folder", ta.path, ta.phase)
	}
	ta.click("Cancel")
	ta.settle()
}

func TestRescanAndNewScan(t *testing.T) {
	root := tree(t)
	ta := newTestApp(t, root)
	ta.click("Choose a folder…")
	ta.settle()
	first := ta.result
	ta.want("Rescan", "New scan")

	writeFile(t, filepath.Join(root, "Movies", "clip.bin"), 4<<20)
	ta.click("Rescan")
	ta.settle()
	if ta.result == first || ta.cur.Child("Movies") == nil {
		t.Fatalf("Rescan did not pick up the new folder; texts %q", ta.tt.Texts())
	}

	ta.click("New scan")
	ta.tt.Frame()
	if ta.result != nil || ta.phase != idle {
		t.Fatalf("New Scan left result %v phase %v", ta.result, ta.phase)
	}
	ta.want("Scan home folder")
}

func TestKeyboardDrillDown(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Choose a folder…")
	ta.settle()
	for i := 0; i < 12 && !ta.tt.Focused("Contents"); i++ {
		ta.tt.Key(0, ui.KeyTab)
	}
	if !ta.tt.Focused("Contents") {
		t.Fatal("Tab never reached the list")
	}
	ta.tt.Key(0, ui.KeyDown) // the first row, Documents
	ta.tt.Key(0, ui.KeyEnter)
	ta.tt.Frame()
	if ta.cur.Name != "Documents" {
		t.Fatalf("Enter opened %q, want Documents", ta.cur.Name)
	}
	ta.tt.Key(ui.Cmd, ui.KeyUp)
	ta.tt.Frame()
	if ta.cur != ta.result.Root {
		t.Errorf("⌘↑ left cur at %q", ta.cur.Name)
	}
}

func TestDeepBreadcrumbsCollapse(t *testing.T) {
	res, leaf := deepResult()
	trail := crumbTrail(leaf)
	if len(trail) != 5 || trail[0] != res.Root || trail[1] != nil || trail[4] != leaf {
		t.Fatalf("trail %v", trail)
	}
	ta := newTestApp(t, t.TempDir())
	ta.result, ta.phase = res, done
	ta.show(leaf)
	ta.tt.Frame()
	ta.click("…")
	ta.tt.Frame()
	if ta.cur != trail[2].Parent {
		t.Errorf("clicking … went to %q, want %q", ta.cur.Name, trail[2].Parent.Name)
	}
}

func TestScanErrorsAreReadable(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "file.txt")
	writeFile(t, f, 1)
	for path, want := range map[string]string{
		filepath.Join(dir, "missing"): "Can't find ",
		f:                             "That's a file, not a folder",
	} {
		ta := newTestApp(t, path)
		ta.click("Choose a folder…")
		ta.settle()
		if !strings.HasPrefix(ta.lastErr, want) {
			t.Errorf("%s: error %q, want prefix %q", path, ta.lastErr, want)
		}
		ta.want(ta.lastErr) // shown in a toast
	}
}
