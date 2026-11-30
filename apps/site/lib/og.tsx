import { ImageResponse } from "next/og"
import { MARK_PATHS } from "@/components/scanner-mark"
import { SCAN } from "@/lib/scan"

export const ogSize = { width: 1200, height: 630 }
export const ogAlt = "Disk Scanner: a 16.5 GB scan of /System/Library shown as one colored bar"

function Mark({ size }: { size: number }) {
  return (
    <svg width={size} height={size} viewBox="0 0 100 100">
      {MARK_PATHS.map(([fill, d]) => (
        <path key={fill} fill={fill} d={d} />
      ))}
    </svg>
  )
}

export function markImage(size: number) {
  return new ImageResponse(
    (
      <div style={{ display: "flex", width: "100%", height: "100%", alignItems: "center", justifyContent: "center", background: "#08090a" }}>
        <Mark size={size * 0.64} />
      </div>
    ),
    { width: size, height: size },
  )
}

// One card for the home page and every docs page. `kicker` replaces
// "by Zakiego" on a docs page, the way ui.md's Social card asks. The home card
// carries the hero's scan bar as its ornament.
export function ogImage({
  kicker,
  title = "See what\u2019s filling up your Mac",
  description = "Scan any folder and find the biggest things first",
}: { kicker?: string; title?: string; description?: string } = {}) {
  return new ImageResponse(
    (
      <div
        style={{
          display: "flex",
          flexDirection: "column",
          justifyContent: "space-between",
          width: "100%",
          height: "100%",
          padding: 72,
          background: "#08090a",
          color: "#f7f8f8",
        }}
      >
        <div style={{ display: "flex", alignItems: "center", gap: 18 }}>
          <Mark size={48} />
          <div style={{ fontSize: 36, fontWeight: 600, letterSpacing: "-0.02em" }}>Disk Scanner</div>
          <div style={{ fontSize: 36, letterSpacing: "-0.02em", color: "#8a8f98" }}>{kicker ?? "by Zakiego"}</div>
        </div>
        <div style={{ display: "flex", flexDirection: "column", gap: 24 }}>
          <div style={{ fontSize: 72, lineHeight: 1.06, fontWeight: 500, letterSpacing: "-0.022em", maxWidth: 980 }}>{title}</div>
          <div style={{ display: "flex", fontSize: 32, color: "#8a8f98", maxWidth: 980 }}>{description}</div>
          {!kicker && (
            <div style={{ display: "flex", gap: 4, width: "100%", height: 40 }}>
              {SCAN.parts.map((part) => (
                <div key={part.name} style={{ display: "flex", flexGrow: part.share, flexBasis: 0, borderRadius: 6, background: part.color }} />
              ))}
            </div>
          )}
        </div>
        <div style={{ display: "flex", fontSize: 32, color: "#8a8f98" }}>diskscanner.zakiego.com</div>
      </div>
    ),
    ogSize,
  )
}
