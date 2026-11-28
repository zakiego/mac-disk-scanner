package scanner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"
	"syscall"
)

// DataVolume is where macOS mounts the writable Data volume. Its contents
// already show up under / through firmlinks (/Users, /Applications,
// /private, ...), so a scan of / skips it to avoid counting them twice.
const DataVolume = "/System/Volumes/Data"

// ErrNotFolder is returned when the root to scan is a file.
var ErrNotFolder = errors.New("not a folder")

// sfDataless is SF_DATALESS from <sys/stat.h>: the entry is a placeholder
// for content that lives in the cloud (iCloud Drive, other file
// providers). Listing a dataless folder makes macOS download its contents
// first, which can take seconds per folder and can't be interrupted.
const sfDataless = 0x40000000

// isDataless reports whether st is a cloud placeholder. Tests swap it.
var isDataless = func(st *syscall.Stat_t) bool { return st.Flags&sfDataless != 0 }

// Defaults for Options fields left at zero.
const (
	DefaultMinFileSize = 64 << 10 // 64 KiB
	DefaultPruneBelow  = 1 << 20  // 1 MiB
)

// Options tunes a scan. The zero value is ready to use.
type Options struct {
	// Concurrency is how many folders are read at once. 0 picks a default
	// from the number of CPUs.
	Concurrency int
	// MinFileSize is the smallest allocated size a file needs to get a
	// node of its own; smaller ones are grouped per folder. 0 means
	// DefaultMinFileSize, a negative value keeps every file.
	MinFileSize int64
	// PruneBelow drops the children of folders (other than the root)
	// whose subtree takes less than this. 0 means DefaultPruneBelow, a
	// negative value never prunes.
	PruneBelow int64
	// CrossVolumes lets the scan enter folders on other volumes (mount
	// points). By default it stays on the volume of the root.
	CrossVolumes bool
	// SkipPaths are absolute folder paths not to enter. A scan of / always
	// skips DataVolume.
	SkipPaths []string
}

// Progress is a snapshot of a running scan.
type Progress struct {
	Files   int64
	Dirs    int64
	Bytes   int64
	Denied  int64
	Cloud   int64
	Current string
}

// Result is a finished scan.
type Result struct {
	Root  *Node
	Files int64
	Dirs  int64
	// Denied counts folders that could not be read (no permission, often
	// macOS privacy protection without Full Disk Access).
	Denied int64
	// DeniedPaths holds the first few of them.
	DeniedPaths []string
	// Cloud counts folders that were not entered because their contents
	// are in the cloud only (iCloud Drive placeholders). They take no
	// space on this disk until downloaded.
	Cloud int64
	// Errors counts entries that vanished or could not be stat'ed.
	Errors int64
	// OtherVolumes counts mount points that were not entered.
	OtherVolumes int64
	// HardLinks counts extra links to files already counted.
	HardLinks int64
}

const maxDeniedPaths = 200

type inode struct {
	dev int32
	ino uint64
}

// Scanner runs one scan. Make one with New, start it with Run, and read
// Progress from any goroutine while it runs.
type Scanner struct {
	opts    Options
	minFile int64
	prune   int64

	files, dirs, bytes, denied atomic.Int64
	errs, otherVol, hardLinks  atomic.Int64
	cloud                      atomic.Int64
	current                    atomic.Pointer[string]

	sem  chan struct{}
	devs map[int32]bool
	skip map[string]bool

	mu          sync.Mutex
	seen        map[inode]struct{}
	deniedPaths []string
}

// New returns a scanner with the given options.
func New(opts Options) *Scanner {
	s := &Scanner{opts: opts, minFile: opts.MinFileSize, prune: opts.PruneBelow}
	if s.minFile == 0 {
		s.minFile = DefaultMinFileSize
	}
	if s.prune == 0 {
		s.prune = DefaultPruneBelow
	}
	n := opts.Concurrency
	if n <= 0 {
		n = min(max(2*runtime.NumCPU(), 4), 32)
	}
	s.sem = make(chan struct{}, n)
	return s
}

// Progress returns how far the scan got. It is safe to call while Run runs.
func (s *Scanner) Progress() Progress {
	p := Progress{
		Files:  s.files.Load(),
		Dirs:   s.dirs.Load(),
		Bytes:  s.bytes.Load(),
		Denied: s.denied.Load(),
		Cloud:  s.cloud.Load(),
	}
	if c := s.current.Load(); c != nil {
		p.Current = *c
	}
	return p
}

// Run scans the folder at root. It returns ctx.Err() if ctx is canceled
// before the scan finishes. A Scanner runs once.
func (s *Scanner) Run(ctx context.Context, root string) (*Result, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	// The root itself may be a symlink (/tmp, /var); its target is what
	// the user means. Symlinks below the root are never followed.
	if r, err := filepath.EvalSymlinks(root); err == nil {
		root = r
	}
	var st syscall.Stat_t
	if err := syscall.Lstat(root, &st); err != nil {
		return nil, &os.PathError{Op: "lstat", Path: root, Err: err}
	}
	if st.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return nil, fmt.Errorf("%s: %w", root, ErrNotFolder)
	}

	s.devs = map[int32]bool{st.Dev: true}
	s.skip = map[string]bool{}
	for _, p := range s.opts.SkipPaths {
		s.skip[filepath.Clean(p)] = true
	}
	if root == "/" {
		// / is the sealed system volume; the firmlinked folders on it
		// live on the Data volume, which has its own device number.
		var data syscall.Stat_t
		if syscall.Lstat(DataVolume, &data) == nil {
			s.devs[data.Dev] = true
		}
		s.skip[DataVolume] = true
	}
	s.seen = map[inode]struct{}{}

	alloc := st.Blocks * 512
	node := &Node{Name: root, Kind: Dir, Size: alloc}
	s.bytes.Add(alloc)
	s.walk(ctx, node, root, true, false)
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	s.mu.Lock()
	denied := slices.Clone(s.deniedPaths)
	s.seen = nil
	s.mu.Unlock()
	return &Result{
		Root:         node,
		Files:        s.files.Load(),
		Dirs:         s.dirs.Load(),
		Denied:       s.denied.Load(),
		DeniedPaths:  denied,
		Cloud:        s.cloud.Load(),
		Errors:       s.errs.Load(),
		OtherVolumes: s.otherVol.Load(),
		HardLinks:    s.hardLinks.Load(),
	}, nil
}

// walk reads the folder n at path, recursing into subfolders either inline
// or, while a concurrency slot is free, on a goroutine of their own. It
// returns once the whole subtree is done and n's totals are final.
// holdsSlot says the caller took a slot of s.sem for this call, which walk
// gives back before it waits on its children so waiting never blocks work.
func (s *Scanner) walk(ctx context.Context, n *Node, path string, isRoot, holdsSlot bool) {
	var wg sync.WaitGroup
	defer func() {
		if holdsSlot {
			<-s.sem
		}
		wg.Wait()
		s.finish(n, isRoot)
	}()
	if ctx.Err() != nil {
		return
	}
	s.current.Store(&path)

	f, err := os.Open(path)
	if err != nil {
		s.fail(n, path, err)
		return
	}
	names, err := f.Readdirnames(-1)
	f.Close()
	if err != nil {
		s.fail(n, path, err)
		if len(names) == 0 {
			return
		}
	}

	small := Node{Name: "Smaller files", Parent: n, Kind: SmallFiles}
	for _, name := range names {
		if ctx.Err() != nil {
			return
		}
		p := path + "/" + name
		if path == "/" {
			p = "/" + name
		}
		var st syscall.Stat_t
		if err := syscall.Lstat(p, &st); err != nil {
			s.errs.Add(1)
			continue
		}
		alloc := st.Blocks * 512

		if st.Mode&syscall.S_IFMT == syscall.S_IFDIR {
			if s.skip[p] {
				continue
			}
			if !s.opts.CrossVolumes && !s.devs[st.Dev] {
				s.otherVol.Add(1)
				continue
			}
			child := &Node{Name: name, Parent: n, Kind: Dir, Size: alloc}
			n.Children = append(n.Children, child)
			s.dirs.Add(1)
			s.bytes.Add(alloc)
			if isDataless(&st) {
				// Its contents are in the cloud only; reading it
				// would download them.
				child.Cloud = true
				s.cloud.Add(1)
				continue
			}
			select {
			case s.sem <- struct{}{}:
				wg.Add(1)
				go func() {
					defer wg.Done()
					s.walk(ctx, child, p, false, true)
				}()
			default:
				s.walk(ctx, child, p, false, false)
			}
			continue
		}

		// Files, symlinks (their own few bytes, never the target),
		// sockets, ...
		s.files.Add(1)
		if st.Nlink > 1 && s.seenBefore(inode{st.Dev, st.Ino}) {
			// Another link to a file already counted: an entry, no space.
			s.hardLinks.Add(1)
			small.Files++
			continue
		}
		s.bytes.Add(alloc)
		if s.minFile > 0 && alloc < s.minFile {
			small.Size += alloc
			small.Apparent += st.Size
			small.Files++
			continue
		}
		n.Children = append(n.Children, &Node{
			Name: name, Parent: n, Kind: File,
			Size: alloc, Apparent: st.Size, Files: 1,
		})
	}
	if small.Files > 0 {
		n.Children = append(n.Children, &small)
	}
}

// finish adds up n's children once they are all done, sorts them, and
// drops them if the subtree is too small to be worth keeping.
func (s *Scanner) finish(n *Node, isRoot bool) {
	for _, c := range n.Children {
		n.Size += c.Size
		n.Apparent += c.Apparent
		n.Files += c.Files
		if c.Kind == Dir {
			n.Dirs += 1 + c.Dirs
		}
	}
	if !isRoot && s.prune > 0 && n.Size < s.prune && len(n.Children) > 0 {
		n.Children = nil
		n.Pruned = true
		return
	}
	sortChildren(n.Children)
	n.Children = slices.Clip(n.Children)
}

func (s *Scanner) seenBefore(k inode) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.seen[k]; ok {
		return true
	}
	s.seen[k] = struct{}{}
	return false
}

func (s *Scanner) fail(n *Node, path string, err error) {
	if errors.Is(err, os.ErrPermission) {
		n.Denied = true
		s.denied.Add(1)
		s.mu.Lock()
		if len(s.deniedPaths) < maxDeniedPaths {
			s.deniedPaths = append(s.deniedPaths, path)
		}
		s.mu.Unlock()
		return
	}
	s.errs.Add(1)
}

// ScanChildren scans the folder n again and returns its children, parented
// to n, without changing n. It only reads n's names, so it can run on
// another goroutine while the UI keeps reading n; hand the result to
// Graft on the UI's goroutine.
func ScanChildren(ctx context.Context, n *Node, opts Options) ([]*Node, error) {
	res, err := New(opts).Run(ctx, n.Path())
	if err != nil {
		return nil, err
	}
	for _, c := range res.Root.Children {
		c.Parent = n
	}
	return res.Root.Children, nil
}

// Graft sets the children of a pruned folder found by ScanChildren. The
// folder keeps the totals of the first scan.
func Graft(n *Node, children []*Node) {
	n.Children = children
	n.Pruned = false
}

// Expand scans a pruned folder again so its children can be shown. It does
// nothing for a node that is not pruned.
func Expand(ctx context.Context, n *Node, opts Options) error {
	if !n.Pruned {
		return nil
	}
	kids, err := ScanChildren(ctx, n, opts)
	if err != nil {
		return err
	}
	Graft(n, kids)
	return nil
}
