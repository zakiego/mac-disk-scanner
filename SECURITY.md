# Security policy

Disk Scanner reads your whole disk when you ask it to, often with Full Disk Access, and installs its own updates. So a way to make it change files, leak what it saw, or ship someone a fake update matters a lot. Thanks for looking.

## Reporting a vulnerability

Please don't open a public issue. Report it privately through GitHub: go to the [Security tab](https://github.com/zakiego/mac-disk-scanner/security/advisories/new) and choose "Report a vulnerability". Only the maintainer sees the report.

Include what you found, how to reproduce it, and what an attacker could do with it. A proof of concept helps but isn't required. Add the Disk Scanner version (Disk Scanner, About Disk Scanner) and your macOS version.

Test on your own Mac.

You'll get a reply within 7 days. Once a fix ships, the advisory is published with credit to you, unless you'd rather stay anonymous.

## Supported versions

Only the latest release gets security fixes.

## Scope

In scope:

- Getting Disk Scanner to delete, move or change a file
- A file or folder name that makes Reveal in Finder run something other than `open -R` on that path
- The app sending anything about your files off your Mac
- Getting the app to install an update that wasn't signed with the release key

Out of scope:

- Bugs in macOS or MyGo. Report those to their projects.
- The app not being notarized. That's known, and the docs say how to open it.
- The marketing site and docs, unless they expose something sensitive.

## How Disk Scanner protects data

- It only reads. Nothing in the app deletes, moves or writes to the folders it scans.
- What it scans stays on your Mac. The only network call is the update check against GitHub Releases.
- Updates are checked against a public key built into the app before they install.
