// Disk Scanner shows what takes up space on a Mac: pick a folder, scan it,
// and drill down through its largest folders and files.
package main

import (
	"log"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"
	"github.com/zakiego/mac-disk-scanner/scanner"
)

func main() {
	a := newApp()
	a.reveal = func(path string) error { return start("open", "-R", path) }
	a.openURL = func(url string) error { return start("open", url) }
	// A folder given on the command line is scanned at launch:
	//   "Disk Scanner.app/Contents/MacOS/Disk Scanner" ~/Downloads
	scanAtLaunch := launchPath(os.Args[1:])
	if os.Getenv("DISK_SCANNER_LOG") != "" {
		a.onScanned = func(res *scanner.Result, took time.Duration) {
			log.Printf("scanned %s: %d bytes, %d files, %d folders, %d denied in %v",
				res.Root.Name, res.Root.Size, res.Files, res.Dirs, res.Denied, took.Round(time.Millisecond))
		}
	}

	// The update window, and a check in the background after launch.
	mygo.Use(native.Plugin)

	mygo.App.WhenReady(func() {
		mygo.App.SetMenu(appMenu())
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Disk Scanner",
			Width:     1040,
			Height:    700,
			MinWidth:  780,
			MinHeight: 520,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.update = win.Update
		if scanAtLaunch != "" {
			a.scanPath(scanAtLaunch)
		}
		a.pickFolder = func(startDir string, chosen func(string)) {
			// Dialog.Open waits for the user, so it can't run on the UI
			// thread.
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent:      win,
					Title:       "Choose a folder to scan",
					ButtonLabel: "Choose",
					DefaultPath: startDir,
					Directory:   true,
				})
				if err == nil && len(paths) > 0 {
					win.Update(func() { chosen(paths[0]) })
				}
			}()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// launchPath returns the first argument that is not a flag. macOS may pass
// flags such as -psn_0_12345 to apps opened from Finder.
func launchPath(args []string) string {
	for _, arg := range args {
		if arg != "" && !strings.HasPrefix(arg, "-") {
			return expandHome(arg)
		}
	}
	return ""
}

// start runs a command without waiting for it.
func start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
