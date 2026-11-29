# Contributing

Thanks for looking. Disk Scanner is a personal project with one maintainer, so small, focused pull requests get reviewed fastest. For anything bigger than a bug fix, open an issue first so we can agree on the approach.

## Setup

- The app: the Go package at the repo root (MyGo native UI, no cgo, no web view).
- `scanner/`: the scanner, independent of the UI, with tests on temp folder trees.
- `apps/site`: the website and docs (Next.js, Fumadocs).

You need macOS and Go (the version in `go.mod`; with an older Go, `GOTOOLCHAIN=auto` downloads the right one). The site needs Node 24 and pnpm (the version in `package.json`).

```bash
GOTOOLCHAIN=auto go tool mygo dev   # the app with live reload
pnpm install
pnpm dev:site                       # the site at http://localhost:4898
```

## Before you open a PR

```bash
GOTOOLCHAIN=auto go vet ./...
GOTOOLCHAIN=auto go test ./...      # scanner and headless UI tests
pnpm --filter @mac-disk-scanner/site typecheck
pnpm --filter @mac-disk-scanner/site test
pnpm --filter @mac-disk-scanner/site build
```

CI runs the same checks.

## Conventions

- Commits, branches, pull requests and changelog entries follow [docs/style/git.md](docs/style/git.md). In short: [Conventional Commits](https://www.conventionalcommits.org), one logical change per commit, and a change someone using Disk Scanner would notice adds one line under `## Unreleased` in `apps/site/content/docs/changelog.mdx`.
- Text follows [docs/style/writing.md](docs/style/writing.md), code follows [docs/style/code.md](docs/style/code.md), and anything visible follows [docs/style/ui.md](docs/style/ui.md). `bash scripts/check-style.sh` checks the writing rules.
- Add or update tests for behavior changes. Scanner tests build their own temp folder trees, never read your real files.
- Disk Scanner never deletes, moves or changes a file. Keep it that way.
- If a change touches how it counts, what the app shows or Full Disk Access, update the docs in `apps/site/content/docs` and `README.md` in the same PR.
- Don't put real names, home paths, phone numbers, emails or tokens in tests, fixtures, screenshots or docs. Use placeholders that are plainly made up.

`AGENTS.md` has the full set of conventions.

## Security

Found a vulnerability? Don't open an issue or a pull request. Follow [SECURITY.md](SECURITY.md).

## Code of conduct

Taking part means following the [code of conduct](CODE_OF_CONDUCT.md).

## License

By contributing, you agree your work is released under the [MIT License](LICENSE).
