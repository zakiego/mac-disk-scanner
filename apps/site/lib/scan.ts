// A real scan of /System/Library on macOS, the numbers the old landing page
// (site/index.html) showed. The hero and the social card both draw it.
export const SCAN = {
  path: "/System/Library",
  total: "16.5 GB",
  detail: "295,376 files · scanned in 3.3 s",
  parts: [
    { name: "AssetsV2", size: "5.1 GB", share: 30.7, color: "#5AA0F5" },
    { name: "PrivateFrameworks", size: "4.7 GB", share: 28.3, color: "#50C3B6" },
    { name: "Frameworks", size: "962 MB", share: 5.8, color: "#F5B647" },
    { name: "LinguisticData", size: "852 MB", share: 5.2, color: "#E08A4E" },
    { name: "Templates", size: "851 MB", share: 5.2, color: "#EE7BAD" },
    { name: "CoreServices", size: "675 MB", share: 4.1, color: "#5FC794" },
    { name: "157 other items", size: "3.4 GB", share: 20.8, color: "#3e3e44" },
  ],
} as const
