export const site = {
  name: "Disk Scanner",
  url: "https://diskscanner.zakiego.com",
  title: "Disk Scanner: see what\u2019s filling up your Mac",
  description:
    "A free, small Mac app that scans any folder and shows the biggest things first, so you know where your disk space went. It never deletes anything.",
  repo: "https://github.com/zakiego/mac-disk-scanner",
  releases: "https://github.com/zakiego/mac-disk-scanner/releases/latest",
  unquarantine: 'xattr -dr com.apple.quarantine "/Applications/Disk Scanner.app"',
  ink: "#08090a",
} as const
