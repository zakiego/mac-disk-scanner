package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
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
	ta.tt = ui.NewTester(ta.view, 900, 640)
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
	ta.want("See what takes up space", "Scan", "Home", "Whole Disk")
}

func TestScanDrillDownAndBack(t *testing.T) {
	ta := newTestApp(t, tree(t))
	ta.click("Scan")
	if ta.phase != scanning || !ta.tt.HasText("Scanning…") {
		t.Fatalf("phase %v after Scan; texts %q", ta.phase, ta.tt.Texts())
	}
	ta.settle()
	if ta.phase != done || ta.cur != ta.result.Root {
		t.Fatalf("phase %v, cur %v", ta.phase, ta.cur)
	}
	ta.want("Documents", "Pictures", "tiny", "1 smaller file", "6 files")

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
	ta.click("Scan")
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
	ta.click("Scan")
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
	ta.click("Scan")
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
	ta.click("Scan")
	ta.settle()
	ta.want("1 folder skipped (no access)", "no access")
	ta.click("Open Settings")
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
	ta.click("Scan")
	ta.want("Cancel")
	ta.click("Cancel")
	ta.settle()
	if ta.phase == scanning {
		t.Fatal("still scanning after Cancel")
	}
	ta.want("Scan")
}

func TestBadPathShowsError(t *testing.T) {
	ta := newTestApp(t, filepath.Join(t.TempDir(), "missing"))
	ta.click("Scan")
	ta.settle()
	if ta.phase != idle || ta.errMsg == "" {
		t.Fatalf("phase %v, err %q", ta.phase, ta.errMsg)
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

