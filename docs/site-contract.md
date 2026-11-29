# Disk Scanner site: design contract

The contract for `apps/site`: the landing page and the docs. Written before building, and the finish gate checks against it. The shared look is in `docs/style/ui.md`. This file only holds what is specific to Disk Scanner.

## Audience and task

Mac users whose disk is filling up and who want to know what's taking the space.

Primary task: see in one screen that it shows where the space went as one bar, largest first, then download it.

## Category default and its opposite

- Default: a "Mac cleaner" page with a giant Clean button, scary red warnings and a "GBs of junk found" counter.
- Predictable opposite: a static screenshot of a file list.
- Neither. The hero is a real scan's result: the total, one stacked bar and its legend, the same picture the app shows.

## Landing page shape

The section order is the one in `docs/style/ui.md`. For Disk Scanner:

- Hero: the headline "See what's filling up your Mac", the sentence "Scan any folder and find the biggest things first", a primary pill to `/docs` and a secondary pill to the latest release, then the scan stage: `16.5 GB`, the `/System/Library` bar and its legend.
- Middle: "Click any folder to go deeper" (the app screenshot, linking `/docs/scanning`), "A report, not a cleaner" (three cards to the docs), "First launch" (the `xattr` command with a copy button, linking `/docs`).
- Closing: "Find out where the space went", with pills to `/docs` and the latest release.

## Content rules

- Facts only: the numbers come from a real scan of `/System/Library` and the measurements in `README.md`. No invented users, savings or prices.
- No home paths or personal folder names in screenshots or examples. System folders only.

## Look

Follows `docs/style/ui.md`, dark only. Specific to Disk Scanner:

- The mark is the app's usage ring, in its dark-theme colors.
- The bar's part colors are the app's palette, used only in the scan bar, its legend and the mark.

## Docs

- Dark only, like the landing, with the landing's palette (`apps/site/app/globals.css`).
- Pages: Quick start, Scanning, How it counts, Full Disk Access, Changelog.

## States and sizes

Static page, so no loading or error states. Works at 390, 768, 1024 and 1440 wide. On a phone the copy comes first, and the total, bar and legend fit in one screen. With reduced motion the bar is drawn at once.
