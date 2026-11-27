package main

import (
	"fmt"
	"strings"

	"github.com/zakiego/mac-disk-scanner/scanner"
)

// Worst-case fixtures for break-ui. They enter through the same boundary a
// real scan does (a scanner.Result), so the view is tested, not a copy.

func dir(name string, size int64, files, dirs int64, kids ...*scanner.Node) *scanner.Node {
	n := &scanner.Node{Name: name, Kind: scanner.Dir, Size: size, Apparent: size, Files: files, Dirs: dirs, Children: kids}
	for _, k := range kids {
		k.Parent = n
	}
	return n
}

func file(name string, size int64) *scanner.Node {
	return &scanner.Node{Name: name, Kind: scanner.File, Size: size, Apparent: size, Files: 1}
}

// worstResult mixes realistic failures across the first rows.
func worstResult() *scanner.Result {
	long := "Screen Recording 2026-11-28 at 00.53.41 (Final Export for Client Review, DO NOT DELETE) v12-final-final.mov"
	small := &scanner.Node{Name: "Smaller files", Kind: scanner.SmallFiles, Size: 1_000, Apparent: 1_000, Files: 1}
	denied := dir("com.apple.TCC", 0, 0, 0)
	denied.Denied = true
	root := dir("/Users/aleksandra.wisniewska-kowalczyk/Library/Mobile Documents/com~apple~CloudDocs/Projects", 4_812_345_678_901, 1_284_912, 98_231,
		dir("Library", 4_100_000_000_000, 1_200_000, 90_000),
		file(long, 612_000_000_000),
		dir("ملفات العمل الأرشيفية لعام ٢٠٢٥", 98_000_000_000, 1, 0),
		dir("📦 Archive 🗂️", 2_000_000_000, 12, 1),
		dir("Jo", 345_678, 1, 0),
		dir("ไฟล์งานเอกสารสำคัญ", 1_000, 0, 1),
		file("a", 0),
		denied,
		small,
	)
	return &scanner.Result{Root: root, Files: 1_284_912, Dirs: 98_231, Denied: 12_345, OtherVolumes: 1}
}

// deepResult puts the current folder 14 levels down.
func deepResult() (*scanner.Result, *scanner.Node) {
	names := strings.Split("Users/aleksandra/Library/Containers/com.microsoft.teams2/Data/Library/Application Support/Microsoft/MSTeams/EBWebView/Default/Service Worker/CacheStorage", "/")
	leaf := dir("a4f1c0e9b7d2e8f36c1b0a9d8e7f6c5b4a3d2e1f0", 2_000_000_000, 3, 0, file("index.txt", 2_000_000_000))
	n := leaf
	for i := len(names) - 1; i >= 0; i-- {
		n = dir(names[i], 2_000_000_000, 3, int64(len(names)-i), n)
	}
	root := dir("/", 2_000_000_000, 3, 15, n)
	return &scanner.Result{Root: root, Files: 3, Dirs: 15}, leaf
}

// oneResult has one child holding everything, and counts of exactly 1.
func oneResult() *scanner.Result {
	root := dir("/Volumes/USB", 1_000_000, 1, 1, dir("DCIM", 1_000_000, 1, 0, file("IMG_0001.HEIC", 1_000_000)))
	return &scanner.Result{Root: root, Files: 1, Dirs: 1, Denied: 1}
}

// emptyResult is a folder with nothing in it.
func emptyResult() *scanner.Result {
	return &scanner.Result{Root: dir("/tmp/empty", 0, 0, 0)}
}

// hugeResult has 10,000 children, all near the same size.
func hugeResult() *scanner.Result {
	kids := make([]*scanner.Node, 10_000)
	for i := range kids {
		kids[i] = file(fmt.Sprintf("frame_%05d.exr", i), int64(48_000_000-i))
	}
	root := dir("/Volumes/Render/shot_042", 480_000_000_000, 10_000, 0, kids...)
	return &scanner.Result{Root: root, Files: 10_000}
}
