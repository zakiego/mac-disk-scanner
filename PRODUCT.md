# Disk Scanner

A small macOS disk usage scanner, in the spirit of DaisyDisk and GrandPerspective. Pick a folder, scan it, and drill down through its biggest folders and files. It's report-only: nothing is ever deleted.

## Users

Mac users whose disk is filling up and who want to know what's taking the space before they decide what to remove.

## Surfaces

- Start screen: Scan home folder, Scan whole disk, Choose a folder….
- Scanning: live files, folders, bytes and the current path, with Cancel (or Esc).
- Results: the total, one stacked bar, a legend and a table largest first, with drill-down, breadcrumbs, back (Cmd + Up) and Reveal in Finder.
- Public site (`apps/site`): the landing page at `/` and the docs under `/docs`. See `docs/site-contract.md`. Until the domain moves, `site/` still serves the old landing page.

## Product truth

- Real allocated size (`st_blocks * 512`), the same number `du` gives, with the apparent size next to it.
- Symlinks are never followed. Each hard-linked file is counted once.
- It stays on the volume it started on. Scanning `/` counts the Data volume once and skips `/System/Volumes/Data`.
- Folders it can't read are skipped and counted. Full Disk Access lets it read most of them.
- Files under 64 KB are grouped per folder, and folders under 1 MB drop their children until opened. A 164 GB home folder peaked at about 170 MB of memory. At rest it uses about 33 MB.
- Report-only: it never deletes, moves or changes a file.
- The app isn't notarized yet. Updates are signed with the release key and checked before they install.

## Visual authority

The app follows `DESIGN.md` (the Ledger result screen). The public site follows `docs/style/ui.md`.
