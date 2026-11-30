# AGENTS.md

Disk Scanner: a small macOS disk usage scanner. Pick a folder, scan it, and drill down through its biggest folders and files. It's report-only: nothing is ever deleted. Pure Go on MyGo's native UI, no cgo, no web view. `README.md` is the source of truth for scope and behavior. Read the section you're working on before writing code.

## Layout

```
*.go                    the app: state and scan lifecycle (app.go), the UI (view.go, palette.go)
scanner/                the scanner, independent of the UI, with tests on temp folder trees
apps/site               the website and docs (Next.js, Fumadocs)
site/, site-og/         the old static landing page, still live until the domain moves to apps/site
docs/                   app screenshots, the shared style rules and the site contract
scripts/                the style check and the release script
```

## Rules

- Report-only. Nothing in the app deletes, moves or writes to the folders it scans. Reveal in Finder runs `open -R` and nothing else (`README.md`).
- Sizes are allocated bytes (`st_blocks * 512`), like `du`. Symlinks are never followed, hard links count once, and a scan stays on its volume (`README.md`, "How it counts").
- Memory stays flat on big scans: small files are grouped and small folders drop their children until opened. Keep the numbers in `README.md` true when this changes.
- Scanner tests build their own temp trees. No test reads the real home folder.
- The app's version also lives in `mygo.json`, and `CHANGELOG.md` holds the release notes the updater shows. Only the release PR moves them (`mac-disk-scanner-release`).
- A change to how it counts, what the app shows or Full Disk Access updates `apps/site/content/docs` and `README.md` in the same PR (`CONTRIBUTING.md`).

## Commands

```bash
GOTOOLCHAIN=auto go vet ./...
GOTOOLCHAIN=auto go test ./...            # scanner and headless UI tests
GOTOOLCHAIN=auto go tool mygo dev         # the app with live reload
GOTOOLCHAIN=auto go tool mygo build       # .app and .dmg in build/darwin-arm64/
pnpm install                              # site dependencies
pnpm dev:site                             # site at http://localhost:4898
pnpm --filter @mac-disk-scanner/site typecheck
pnpm --filter @mac-disk-scanner/site test
pnpm --filter @mac-disk-scanner/site build
bash scripts/check-style.sh               # writing rules (pnpm check:style)
bash scripts/check-style.test.sh          # the style check's self-test
node scripts/release.ts check             # changelog and version agree
node scripts/release.ts suggest           # the next bump, read from Unreleased
```

CI (`.github/workflows/ci.yml`) runs the Go, site and style checks on every push and PR. `release.yml` builds and publishes the app when a `v*` tag is pushed.

In T3, `t3.json` declares Setup Worktree, Clean Worktree, App dev, Site dev, Test and Typecheck. Import the actions in Settings > Projects > Actions.

## Versions and changelog

- SemVer. The version lives only in the root `package.json` `"version"`. It is `0.0.0` until the first release, which is `0.1.0`.
- The changelog is `apps/site/content/docs/changelog.mdx` (https://diskscanner.zakiego.com/docs/changelog). Every user-visible PR adds one short line under `## Unreleased` in the same PR, ending with its PR link once the PR is open. `node scripts/release.ts check` fails when the changelog and the version disagree.
- A release is a PR from `release/vX.Y.Z`, opened with `node scripts/release.ts open <bump>`. Merging it is the maintainer's yes, and `node scripts/release.ts tag-merged` tags it after. Other PRs never bump the version. Never bump it by hand.
- `docs/style/git.md` has the full rules.

In this repo, MyGo also needs the version in `mygo.json`, and the updater shows `CHANGELOG.md` as release notes. The release PR syncs both (`mac-disk-scanner-release`). Disk Scanner released 0.1.0 and 0.2.0 before this changelog existed.

## Style

- `docs/style/writing.md`: every piece of text. `bash scripts/check-style.sh` checks it.
- `docs/style/code.md`: every code change.
- `docs/style/ui.md`: the public site's shared look.
- `docs/style/git.md`: branches, commits, pull requests, changelog entries and releases.
- `PRODUCT.md`, `DESIGN.md`, `docs/site-contract.md`: what is specific to this product.

In this repo:

- The product is "Disk Scanner" in copy. The repo and the Go module are `mac-disk-scanner`, and the domain is diskscanner.zakiego.com.
- The MyGo skills in `.agents/skills/mygo-*` come from MyGo. Don't edit them here.

## Skills

Repo workflows live in `.agents/skills/` (`.claude/skills` links there). Use them instead of improvising:

- `mac-disk-scanner-changelog`: add an Unreleased entry for a user-visible change.
- `mac-disk-scanner-release`: tag the merged release, open the next release PR.
- `mac-disk-scanner-pr`: checks and conventions before opening a PR against `main`.
- `mygo-maintenance`, `mygo-native-modules`: MyGo's own guides.
