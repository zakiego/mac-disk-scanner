---
name: mac-disk-scanner-changelog
description: Add a Disk Scanner change to the Unreleased section of the docs changelog (apps/site/content/docs/changelog.mdx). Use whenever a branch changes something a person using Disk Scanner would notice (a feature, a fix, a behavior or setting change) and before opening its PR, or when asked to "add a changelog entry", "update the changelog" or "note this in the changelog".
---

# Disk Scanner changelog entry

Every PR that changes what Disk Scanner does for the person using it adds its line to `## Unreleased` in `apps/site/content/docs/changelog.mdx`, in the same PR. The release skill (`mac-disk-scanner-release`) later moves that section under a version. Never write a version heading yourself, and never bump `package.json`.

## Does this PR need one?

Yes: features, fixes a user could hit, changed behavior or defaults, changes to what gets counted, new or changed menus and screens, install changes.

No: refactors with no visible effect, tests, internal tooling, typo fixes in code comments, agent skills. When unsure, add it. Cutting a line at release time is cheap; finding a missing one isn't.

## How to write it

1. Open the file and find `## Unreleased`. If its body is `Nothing yet.`, replace that line.
2. Put the line under the category it belongs to, creating the heading if needed. Headings go in this order, and only these exist (`CATEGORIES` in `apps/site/lib/changelog.ts`):
   - `### Breaking`: anything the person running it has to do on upgrade. Always first, entries have no type.
   - `### Scanner`: what gets counted and how (`scanner/`).
   - `### App`: the window, the results, menus and Full Disk Access.
   - `### Install and updates`: the disk image and in-app updates.
   - `### Site`: the website and docs (`apps/site`).
3. Start the line with its type: `Added: `, `Changed: ` or `Fixed: `. Inside a category, keep Added, then Changed, then Fixed. The type picks the version bump (`node scripts/release.ts suggest` reads it), so mark it honestly: a new feature marked Fixed would ship as a quiet patch.
4. One line per change, kept short. One sentence of about 15 words, two short sentences at most, and never over 30 words (the check fails past that):
   - Say what they'll notice, not how it works.
   - The why, the limits and the edge cases go in the docs page and the PR body. The PR link takes the reader there.
   - Name the surface: the screen, the menu item, the button, the setting.
   - Breaking lines end with what to do on upgrade. Several steps go in a nested list under the line.
   - Plain English, no em dashes, no bold, no marketing words (`docs/style/writing.md`).
5. End the line with its PR link: `([#123](https://github.com/zakiego/mac-disk-scanner/pull/123))`. A change that took several PRs lists them. The number only exists once the PR is open, so open the PR first (`mac-disk-scanner-pr`), then add the link and push it as a follow-up commit (`docs(changelog): link the PR`).
6. Check it parses:
   ```bash
   node scripts/release.ts check
   ```
   An Unreleased line may wait for its link until the PR is open, but a release won't be cut without it.

## Example

```md
## Unreleased

### Scanner

- Fixed: Folders that can't be read are counted as skipped instead of as 0 bytes. ([#151](https://github.com/zakiego/mac-disk-scanner/pull/151))
```
