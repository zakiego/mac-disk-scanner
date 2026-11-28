package scanner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// write makes a file of n bytes of real (non-sparse) data.
func write(t *testing.T, path string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	b := make([]byte, n)
	for i := range b {
		b[i] = byte(i*7 + 1)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// allocated is what the scanner should count for a path: its blocks.
func allocated(t *testing.T, path string) int64 {
	t.Helper()
	var st syscall.Stat_t
	if err := syscall.Lstat(path, &st); err != nil {
		t.Fatal(err)
	}
	return st.Blocks * 512
}

// duTotal adds up the allocated size of everything under root, the way the
// scanner should: no symlink targets, each hard-linked inode once.
func duTotal(t *testing.T, root string) int64 {
	t.Helper()
	seen := map[uint64]bool{}
	var total int64
	err := filepath.Walk(root, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		var st syscall.Stat_t
		if err := syscall.Lstat(p, &st); err != nil {
			return err
		}
		if st.Mode&syscall.S_IFMT != syscall.S_IFDIR && st.Nlink > 1 {
			if seen[st.Ino] {
				return nil
			}
			seen[st.Ino] = true
		}
		total += st.Blocks * 512
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func run(t *testing.T, root string, opts Options) *Result {
	t.Helper()
	res, err := New(opts).Run(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestSizesAreAllocatedBlocks(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "big.bin"), 300<<10)
	write(t, filepath.Join(root, "a", "medium.bin"), 100<<10)
	write(t, filepath.Join(root, "a", "b", "tiny.txt"), 10)

	res := run(t, root, Options{MinFileSize: -1, PruneBelow: -1})
	if want := duTotal(t, root); res.Root.Size != want {
		t.Errorf("root size %d, want %d (sum of blocks)", res.Root.Size, want)
	}
	if res.Root.Apparent != 300<<10+100<<10+10 {
		t.Errorf("apparent %d, want the file lengths", res.Root.Apparent)
	}
	if res.Files != 3 || res.Dirs != 2 {
		t.Errorf("files %d dirs %d, want 3 and 2", res.Files, res.Dirs)
	}
	if res.Root.Files != 3 || res.Root.Dirs != 2 || res.Root.Items() != 5 {
		t.Errorf("root files %d dirs %d items %d", res.Root.Files, res.Root.Dirs, res.Root.Items())
	}

	// Sorted largest first, with the file's own blocks.
	big := res.Root.Children[0]
	if big.Name != "big.bin" || big.Size != allocated(t, filepath.Join(root, "big.bin")) {
		t.Errorf("first child %q size %d", big.Name, big.Size)
	}
	a := res.Root.Child("a")
	if a == nil || !a.IsDir() || a.Child("b") == nil {
		t.Fatalf("folder a missing or wrong: %+v", a)
	}
	if got := a.Child("b").Child("tiny.txt").Path(); got != filepath.Join(res.Root.Name, "a", "b", "tiny.txt") {
		t.Errorf("path %q", got)
	}
}

func TestSparseFileCountsAllocatedNotApparent(t *testing.T) {
	root := t.TempDir()
	f, err := os.Create(filepath.Join(root, "sparse.img"))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.Truncate(100 << 20); err != nil {
		t.Fatal(err)
	}
	f.Close()

	res := run(t, root, Options{MinFileSize: -1})
	if res.Root.Apparent != 100<<20 {
		t.Errorf("apparent %d, want 100 MiB", res.Root.Apparent)
	}
	if res.Root.Size >= 1<<20 {
		t.Errorf("allocated %d for an empty sparse file, want well under 1 MiB", res.Root.Size)
	}
}

func TestSymlinksAreNotFollowed(t *testing.T) {
	outside := t.TempDir()
	write(t, filepath.Join(outside, "huge.bin"), 2<<20)
	write(t, filepath.Join(outside, "dir", "huge2.bin"), 2<<20)

	root := t.TempDir()
	write(t, filepath.Join(root, "real.bin"), 100<<10)
	if err := os.Symlink(filepath.Join(outside, "huge.bin"), filepath.Join(root, "file-link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "dir"), filepath.Join(root, "dir-link")); err != nil {
		t.Fatal(err)
	}

	res := run(t, root, Options{MinFileSize: -1})
	if res.Root.Size >= 1<<20 {
		t.Errorf("size %d: a symlink target was counted", res.Root.Size)
	}
	if want := duTotal(t, root); res.Root.Size != want {
		t.Errorf("size %d, want %d", res.Root.Size, want)
	}
	if res.Dirs != 0 {
		t.Errorf("dirs %d: the symlink to a folder was entered", res.Dirs)
	}
	if l := res.Root.Child("dir-link"); l == nil || l.IsDir() {
		t.Errorf("dir-link should be a plain entry, got %+v", l)
	}
}

func TestHardLinksCountOnce(t *testing.T) {
	root := t.TempDir()
	orig := filepath.Join(root, "a", "orig.bin")
	write(t, orig, 1<<20)
	if err := os.MkdirAll(filepath.Join(root, "b"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(root, "b", "link1.bin"), filepath.Join(root, "b", "link2.bin")} {
		if err := os.Link(orig, p); err != nil {
			t.Fatal(err)
		}
	}

	res := run(t, root, Options{MinFileSize: -1})
	if res.HardLinks != 2 {
		t.Errorf("hard links %d, want 2", res.HardLinks)
	}
	fileSize := allocated(t, orig)
	if res.Root.Size >= 2*fileSize {
		t.Errorf("size %d counts the 1 MiB file more than once (%d each)", res.Root.Size, fileSize)
	}
	if want := duTotal(t, root); res.Root.Size != want {
		t.Errorf("size %d, want %d", res.Root.Size, want)
	}
	if res.Files != 3 {
		t.Errorf("files %d, want 3 entries", res.Files)
	}
}

func TestPermissionDeniedIsSkippedAndCounted(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads everything")
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "ok.bin"), 100<<10)
	locked := filepath.Join(root, "locked")
	write(t, filepath.Join(locked, "secret.bin"), 1<<20)
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })

	res := run(t, root, Options{MinFileSize: -1})
	if res.Denied != 1 || len(res.DeniedPaths) != 1 || filepath.Base(res.DeniedPaths[0]) != "locked" {
		t.Fatalf("denied %d %q, want the locked folder", res.Denied, res.DeniedPaths)
	}
	n := res.Root.Child("locked")
	if n == nil || !n.Denied || len(n.Children) != 0 {
		t.Errorf("locked node %+v", n)
	}
	if res.Root.Size >= 1<<20 {
		t.Errorf("size %d includes the unreadable file", res.Root.Size)
	}
}

func TestSmallFilesAreGroupedAndSmallFoldersPruned(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"a.txt", "b.txt", "c.txt"} {
		write(t, filepath.Join(root, name), 100)
	}
	write(t, filepath.Join(root, "big.bin"), 200<<10)
	write(t, filepath.Join(root, "tinydir", "x.txt"), 10)
	write(t, filepath.Join(root, "tinydir", "y.txt"), 10)
	write(t, filepath.Join(root, "bigdir", "z.bin"), 2<<20)

	res := run(t, root, Options{MinFileSize: 64 << 10, PruneBelow: 1 << 20})
	var small *Node
	for _, c := range res.Root.Children {
		if c.Kind == SmallFiles {
			small = c
		}
	}
	if small == nil || small.Files != 3 || small.Items() != 3 {
		t.Fatalf("smaller files node %+v, want 3 files", small)
	}
	if small.Path() != res.Root.Name {
		t.Errorf("smaller files path %q", small.Path())
	}
	if res.Root.Child("a.txt") != nil {
		t.Error("tiny file got its own node")
	}
	if res.Root.Child("big.bin") == nil {
		t.Error("big file lost its node")
	}

	tiny := res.Root.Child("tinydir")
	if tiny == nil || !tiny.Pruned || tiny.Children != nil || tiny.Files != 2 {
		t.Fatalf("tinydir %+v, want pruned with 2 files counted", tiny)
	}
	big := res.Root.Child("bigdir")
	if big == nil || big.Pruned || big.Child("z.bin") == nil {
		t.Fatalf("bigdir %+v, want kept", big)
	}
	if want := duTotal(t, root); res.Root.Size != want {
		t.Errorf("size %d, want %d: grouping must not change totals", res.Root.Size, want)
	}

	// Opening a pruned folder scans it again.
	size := tiny.Size
	if err := Expand(context.Background(), tiny, Options{MinFileSize: -1}); err != nil {
		t.Fatal(err)
	}
	if tiny.Pruned || len(tiny.Children) != 2 || tiny.Children[0].Parent != tiny || tiny.Size != size {
		t.Errorf("expanded tinydir %+v", tiny)
	}
}

func TestSkipPaths(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "keep", "a.bin"), 100<<10)
	write(t, filepath.Join(root, "skip", "b.bin"), 1<<20)
	real, _ := filepath.EvalSymlinks(root)

	res := run(t, root, Options{SkipPaths: []string{filepath.Join(real, "skip")}})
	if res.Root.Child("skip") != nil || res.Root.Size >= 1<<20 {
		t.Errorf("skipped folder was scanned: size %d", res.Root.Size)
	}
}

func TestCancel(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "a", "b.bin"), 10)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := New(Options{}).Run(ctx, root); !errors.Is(err, context.Canceled) {
		t.Errorf("err %v, want context.Canceled", err)
	}
}

func TestProgressMatchesResult(t *testing.T) {
	root := t.TempDir()
	for i := range 50 {
		write(t, filepath.Join(root, string(rune('a'+i%5)), string(rune('a'+i))+".bin"), 1000*i)
	}
	s := New(Options{Concurrency: 3})
	res, err := s.Run(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	p := s.Progress()
	if p.Files != res.Files || p.Dirs != res.Dirs || p.Bytes != res.Root.Size {
		t.Errorf("progress %+v, result files %d dirs %d size %d", p, res.Files, res.Dirs, res.Root.Size)
	}
	if p.Current == "" {
		t.Error("no current path reported")
	}
}

func TestRootMustBeFolder(t *testing.T) {
	root := t.TempDir()
	f := filepath.Join(root, "f")
	write(t, f, 1)
	if _, err := New(Options{}).Run(context.Background(), f); err == nil {
		t.Error("scanning a file should fail")
	}
}

// Scanning / must not enter the Data volume path itself, since its
// contents are already reached through the firmlinks. Only checks the
// option wiring, without scanning the disk.
func TestRootSkipsDataVolume(t *testing.T) {
	s := New(Options{})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s.Run(ctx, "/")
	if !s.skip[DataVolume] {
		t.Errorf("scan of / does not skip %s", DataVolume)
	}
}

func TestDatalessFoldersAreNotEntered(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "local", "a.bin"), 100<<10)
	cloud := filepath.Join(root, "Notes.mindnode")
	write(t, filepath.Join(cloud, "resources", "b.bin"), 100<<10)

	var st syscall.Stat_t
	if err := syscall.Lstat(cloud, &st); err != nil {
		t.Fatal(err)
	}
	// SF_DATALESS can't be set from user space, so mark the folder by inode.
	orig := isDataless
	isDataless = func(s *syscall.Stat_t) bool { return s.Ino == st.Ino && s.Dev == st.Dev }
	t.Cleanup(func() { isDataless = orig })

	res := run(t, root, Options{MinFileSize: -1, PruneBelow: -1})
	if res.Cloud != 1 {
		t.Errorf("Cloud = %d, want 1", res.Cloud)
	}
	n := res.Root.Child("Notes.mindnode")
	if n == nil || !n.Cloud || len(n.Children) != 0 {
		t.Fatalf("cloud folder node %+v, want Cloud with no children", n)
	}
	if res.Files != 1 {
		t.Errorf("Files = %d, want 1 (the cloud folder's file is not read)", res.Files)
	}
}

func TestIsDatalessReadsTheFlag(t *testing.T) {
	if !isDataless(&syscall.Stat_t{Flags: sfDataless}) {
		t.Error("SF_DATALESS not detected")
	}
	if isDataless(&syscall.Stat_t{Flags: 0x20 /* UF_COMPRESSED */}) {
		t.Error("compressed reported as dataless")
	}
}
