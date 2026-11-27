// Disk Scanner shows what takes up space on a Mac: pick a folder, scan it,
// and drill down through its largest folders and files.
package main

import (
	"log"
	"os/exec"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func main() {
	a := newApp()
	a.reveal = func(path string) error { return start("open", "-R", path) }
	a.openURL = func(url string) error { return start("open", url) }

	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     "Disk Scanner",
			Width:     880,
			Height:    620,
			MinWidth:  640,
			MinHeight: 420,
			StateKey:  "main",
			Content:   ui.View(a.view),
		})
		a.update = win.Update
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

// start runs a command without waiting for it.
func start(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
