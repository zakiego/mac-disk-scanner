// The app's mark, the dark-theme colors from site/assets/mark-dark.svg: a
// usage ring split the way the result bar splits a folder.
export const MARK_PATHS: [string, string][] = [
  ["#5AA0F5", "M54.00 0.16A50 50 0 0 1 77.51 91.75L63.21 70.04A24 24 0 0 0 51.92 26.08Z"],
  ["#50C3B6", "M70.51 95.60A50 50 0 0 1 6.60 74.84L29.17 61.92A24 24 0 0 0 59.84 71.89Z"],
  ["#F5B647", "M3.20 67.61A50 50 0 0 1 9.05 21.31L30.34 36.23A24 24 0 0 0 27.54 58.45Z"],
  ["#E08A4E", "M14.14 15.15A50 50 0 0 1 46.00 0.16L48.08 26.08A24 24 0 0 0 32.79 33.27Z"],
]

export function ScannerMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 100 100" aria-hidden="true" className={className}>
      {MARK_PATHS.map(([fill, d]) => (
        <path key={fill} fill={fill} d={d} />
      ))}
    </svg>
  )
}
