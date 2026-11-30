# Disk Scanner

A small macOS disk usage scanner, in the spirit of DaisyDisk and GrandPerspective. Pick a folder, scan it, and drill down through its biggest folders and files. It's report-only: nothing is ever deleted.

[Website](https://diskscanner.zakiego.com) · [Docs](https://diskscanner.zakiego.com/docs) · [Changelog](https://diskscanner.zakiego.com/docs/changelog)

> [!NOTE]
> Disk Scanner is experimental and still early. Things may change between releases, so double-check a size before you delete anything because of it.

![Disk Scanner showing a scan of /System/Library: 16.5 GB, with AssetsV2 and PrivateFrameworks taking most of it](docs/screenshot-dark.png)

Built with [MyGo](https://mygo.run) native UI, so it's pure Go: no cgo, no JavaScript, no webview. The app is a 10 MB bundle and idles at about 33 MB of memory.

## Features

- Scans your home folder, the whole startup disk (`/`), or any folder you choose. Rescan or start a new scan from the top bar.
- Shows live progress while scanning (files, folders, bytes, current path), with Cancel (or Esc).
- Shows one stacked bar of where a folder's space goes, then a table of everything in it, largest first, with item count, size and share.
- Click a folder in the table or in the bar's legend, or pick it with the arrow keys and press Enter, to drill down. Go back with the back button, the breadcrumbs, or ⌘↑.
- "Reveal in Finder" (the magnifier on each row) runs `open -R <path>`.

## How it works

- Real allocated size (`st_blocks * 512`), the same number `du` gives. The apparent size (file lengths) is shown next to it. They differ for sparse files and for APFS-compressed system files.
- Symlinks are never followed. Each hard-linked file is counted once (deduped by device and inode).
- It stays on the volume it started on. Scanning `/` includes the Data volume once through its firmlinks (`/Users`, `/Applications`, ...) and skips `/System/Volumes/Data` so nothing is counted twice. Other mount points are skipped and reported.
- Folders it can't read are skipped and counted, shown as "N folders skipped (no access)".

To keep memory flat on big scans, files under 64 KB are grouped into one "smaller files" row per folder, and folders under 1 MB total keep their totals but drop their children. Opening one of those scans it again on demand. Scanning a 164 GB home folder (2.8 million files, 327k folders) peaked at about 170 MB and settled at about 108 MB.

- `scanner/`: the scanner, independent of the UI, with tests on temp folder trees (sizes, sparse files, symlinks, hard links, permission denied, pruning, cancel).
- `app.go`: app state and scan lifecycle.
- `view.go`, `palette.go`: the UI. `DESIGN.md` records design decisions.
- `main_test.go`: `ui.NewTester` tests that scan, drill down, go back, and reveal.
- `apps/site/`: the website and docs (Next.js, Fumadocs).

## Quick start

Download the `.dmg` from the [latest release](https://github.com/zakiego/mac-disk-scanner/releases/latest) and drag Disk Scanner to Applications. It runs on Apple silicon and Intel Macs.

The app isn't notarized yet, so a downloaded build needs this once before it opens (right-click › Open no longer works on macOS 15 and later):

```bash
xattr -dr com.apple.quarantine "/Applications/Disk Scanner.app"
```

## Configuration

There's nothing to configure. Full Disk Access is the one setting that changes what it sees.

macOS privacy protection hides some folders (Mail, Messages, Safari, other apps' containers) from apps that don't have Full Disk Access. They show up as skipped. To include them:

1. Open System Settings › Privacy & Security › Full Disk Access (the "Open settings" button in the app goes there).
2. Add Disk Scanner and turn it on.
3. Quit and reopen the app, then scan again.

## Deployment

Pushing a `vX.Y.Z` tag runs `.github/workflows/release.yml`, which tests, builds for Apple silicon and Intel, signs the update archive and publishes a GitHub release that installed apps pick up as an update. The tag has to match `version` in `mygo.json`. Releases are cut with `node scripts/release.ts`, see `AGENTS.md`.

The site in `apps/site` builds to a static folder (`apps/site/out`) and isn't deployed yet. The page at diskscanner.zakiego.com is still the old one in `site/`.

## Development

Needs Go 1.27+ (with an older Go, `GOTOOLCHAIN=auto` downloads the right one).

```bash
GOTOOLCHAIN=auto go test ./...              # scanner and UI tests, headless
GOTOOLCHAIN=auto go tool mygo build         # build/darwin-arm64/Disk Scanner.app and a .dmg
open "build/darwin-arm64/Disk Scanner.app"
```

`go tool mygo dev` runs it with live reload. Passing a folder on the command line scans it at launch:

```bash
"build/darwin-arm64/Disk Scanner.app/Contents/MacOS/Disk Scanner" ~/Downloads
```

The site needs Node 24 and pnpm (the version in `package.json`):

```bash
pnpm install
pnpm dev:site    # http://localhost:4898
```

## Contributing

Bug reports and small fixes are welcome. [CONTRIBUTING.md](CONTRIBUTING.md) has the setup and the conventions, and the [code of conduct](CODE_OF_CONDUCT.md) applies. Report a vulnerability privately, the way [SECURITY.md](SECURITY.md) describes.

## License

[MIT](LICENSE)
