// Package scanner walks a directory tree and sums the disk space it uses.
//
// It counts allocated blocks (what the files really take on disk), never
// follows symlinks, counts each hard-linked file once, stays on the volume
// it started on, and skips folders it has no access to while counting them.
//
// To keep memory flat on a full-disk scan it keeps a node for every folder
// but only for files of at least Options.MinFileSize; smaller files in a
// folder are folded into one "smaller files" node. Folders whose whole
// subtree is below Options.PruneBelow keep their totals but drop their
// children; Expand scans one of those again when the user opens it.
package scanner

import (
	"cmp"
	"path/filepath"
	"slices"
)

// Kind tells what a Node stands for.
type Kind uint8

const (
	// File is a single file (or symlink, or other non-directory entry).
	File Kind = iota
	// Dir is a folder.
	Dir
	// SmallFiles groups the files of a folder that are below
	// Options.MinFileSize.
	SmallFiles
)

// Node is one entry of the scanned tree.
type Node struct {
	// Name is the entry's name; for the root it is the full path scanned.
	Name   string
	Parent *Node
	// Children is sorted by Size, largest first. It is nil for files, and
	// for folders that were pruned (see Pruned).
	Children []*Node
	// Size is the allocated size in bytes: blocks on disk.
	Size int64
	// Apparent is the sum of the files' lengths in bytes.
	Apparent int64
	// Files counts the files in the subtree (for SmallFiles, how many were
	// grouped).
	Files int64
	// Dirs counts the folders below this one.
	Dirs int64
	Kind Kind
	// Denied is set on a folder that could not be read.
	Denied bool
	// Cloud is set on a folder whose contents are in the cloud only, so it
	// was not entered.
	Cloud bool
	// Pruned is set on a folder whose subtree was too small to keep in
	// memory: its totals are right but its Children are gone.
	Pruned bool
}

// IsDir reports whether the node is a folder.
func (n *Node) IsDir() bool { return n.Kind == Dir }

// Path returns the absolute path of the node. SmallFiles nodes have no path
// of their own and return their folder's.
func (n *Node) Path() string {
	if n.Parent == nil {
		return n.Name
	}
	if n.Kind == SmallFiles {
		return n.Parent.Path()
	}
	return filepath.Join(n.Parent.Path(), n.Name)
}

// Items is the number of entries below a folder (files plus folders), or the
// number of files a SmallFiles node groups. It is 0 for a single file.
func (n *Node) Items() int64 {
	switch n.Kind {
	case Dir:
		return n.Files + n.Dirs
	case SmallFiles:
		return n.Files
	}
	return 0
}

// Ancestors returns the chain from the root down to n, n included.
func (n *Node) Ancestors() []*Node {
	var out []*Node
	for p := n; p != nil; p = p.Parent {
		out = append(out, p)
	}
	slices.Reverse(out)
	return out
}

// Child returns the direct child named name, or nil.
func (n *Node) Child(name string) *Node {
	for _, c := range n.Children {
		if c.Name == name && c.Kind != SmallFiles {
			return c
		}
	}
	return nil
}

func sortChildren(children []*Node) {
	slices.SortFunc(children, func(a, b *Node) int {
		if c := cmp.Compare(b.Size, a.Size); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
}
