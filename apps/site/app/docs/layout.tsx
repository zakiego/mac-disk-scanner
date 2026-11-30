import { DocsLayout } from "fumadocs-ui/layouts/docs"
import { ScannerMark } from "@/components/scanner-mark"
import { source } from "@/lib/source"

export default function Layout({ children }: LayoutProps<"/docs">) {
  return (
    <DocsLayout
      tree={source.getPageTree()}
      nav={{
        title: (
          <span className="flex items-center gap-2 text-[15px] font-[510] tracking-[-0.011em]">
            <ScannerMark className="size-5" />
            Disk Scanner
          </span>
        ),
        url: "/",
      }}
      themeSwitch={{ enabled: false }}
    >
      {children}
    </DocsLayout>
  )
}
