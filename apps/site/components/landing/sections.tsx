import { Button } from "@ui-sdk/react/button"
import { SCAN } from "@/lib/scan"
import { site } from "@/lib/site"
import { CopyCommand } from "./copy-command"

const CONTAINER = "mx-auto max-w-[1200px] px-4 sm:px-6 lg:px-8"
const PRIMARY =
  "inline-flex items-center rounded-full bg-invert font-[510] text-ink transition-[background-color,scale] duration-150 hover:bg-white active:scale-[0.97]"
const SECONDARY =
  "inline-flex items-center rounded-full font-[510] text-fg shadow-[inset_0_0_0_1px_rgb(255_255_255/0.14)] transition-[background-color,scale] duration-150 hover:bg-white/[0.06] active:scale-[0.97]"
const SMALL = "h-8 px-3 text-[13px]"
const LARGE = "h-11 px-5 text-[16px]"
const SECTION_TITLE = "text-[clamp(1.75rem,1.2rem+2.2vw,3rem)] leading-[1.1] font-[510] tracking-[-0.022em] text-balance"
const CARD =
  "flex h-full flex-col gap-2 rounded-xl border border-line bg-panel p-5 transition-colors duration-150 hover:border-line-2 hover:bg-[#141516]"

function ScanStage() {
  return (
    <figure className="stage relative mt-14 overflow-hidden rounded-xl border border-line p-5 sm:p-8 md:mt-20 md:p-10">
      <div className="flex flex-wrap items-baseline gap-x-5 gap-y-2">
        <strong className="text-[64px] leading-none font-[590] tracking-[-0.03em] tabular-nums md:text-[96px]">{SCAN.total}</strong>
        <span className="text-[13px] text-muted tabular-nums">
          {SCAN.path} · {SCAN.detail}
        </span>
      </div>
      <div className="mt-7 flex h-10 w-full gap-[3px] md:h-14" aria-hidden="true">
        {SCAN.parts.map((part, i) => (
          <div
            key={part.name}
            className="scan-part rounded-md"
            style={{ flex: `${part.share} 1 0`, background: part.color, animationDelay: `${300 + i * 40}ms` }}
          />
        ))}
      </div>
      <ul className="mt-5 flex flex-wrap gap-x-7 gap-y-2.5">
        {SCAN.parts.map((part) => (
          <li key={part.name} className="flex items-baseline gap-2 text-[13px] text-fg-2">
            <span className="size-2 -translate-y-px self-center rounded-full" style={{ background: part.color }} aria-hidden="true" />
            {part.name} <b className="font-[510] text-fg tabular-nums">{part.size}</b>{" "}
            <em className="text-muted not-italic tabular-nums">{part.share}%</em>
          </li>
        ))}
      </ul>
      <figcaption className="sr-only">A real scan of {SCAN.path}: {SCAN.total}, largest folders first</figcaption>
    </figure>
  )
}

export function Hero() {
  return (
    <section aria-labelledby="hero" className={`${CONTAINER} pt-12 pb-24 md:pt-20 md:pb-32`}>
      <p className="enter mb-5 flex h-[26px] w-fit items-center gap-1.5 rounded-full bg-white/[0.04] pr-[11px] pl-[9px] text-[12px] font-[510] text-[#d0d6e0] shadow-[inset_0_0_0_1px_rgb(255_255_255/0.12)]">
        <span aria-hidden="true" className="size-1.5 rounded-full bg-[#e2b340] shadow-[0_0_0_3px_rgb(226_179_64/0.16)]" />
        Experimental
      </p>
      <h1
        id="hero"
        className="-ml-0.5 max-w-[780px] text-[clamp(2.375rem,1.4rem+4vw,4rem)] leading-[1.05] font-[510] tracking-[-0.022em] text-balance"
      >
        <span className="enter-blur inline-block">See what&rsquo;s filling up</span>{" "}
        <span className="enter-blur inline-block [--delay:80ms]">your Mac</span>
      </h1>
      <p className="enter mt-5 max-w-[480px] text-[15px] leading-6 text-pretty text-muted [--delay:200ms] md:text-[17px] md:leading-[27px]">
        Scan any folder and find the biggest things first
      </p>
      <div className="enter mt-8 flex flex-wrap gap-3 [--delay:260ms]">
        <Button render={<a href="/docs" />} className={`${PRIMARY} ${SMALL}`}>
          Read the docs
        </Button>
        <Button render={<a href={site.releases} />} className={`${SECONDARY} ${SMALL}`}>
          Download for Mac
        </Button>
      </div>
      <ScanStage />
    </section>
  )
}

export function Drill() {
  return (
    <section aria-labelledby="drill" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} py-24 md:py-32`}>
        <h2 id="drill" className={SECTION_TITLE}>
          Click any folder to go deeper. <span className="text-muted">Reveal anything in Finder.</span>
        </h2>
        <a href="/docs/scanning" className="stage relative mt-12 block overflow-hidden rounded-xl border border-line p-3 sm:p-5">
          <img
            src="/hero-dark.webp"
            width={2400}
            height={1520}
            loading="lazy"
            decoding="async"
            alt="Disk Scanner showing /System/Library/Frameworks: 966 MB, with Vision.framework the largest at 162 MB"
            className="block h-auto w-full rounded-lg"
          />
        </a>
      </div>
    </section>
  )
}

const PRINCIPLES: { title: string; text: string; href: string }[] = [
  { title: "Counts real disk use", text: "Allocated size, the same totals du gives, with hard links counted once.", href: "/docs/how-it-counts" },
  { title: "Never deletes anything", text: "It only reports. You decide what goes, in Finder.", href: "/docs/scanning" },
  { title: "Small and native", text: "Pure Go with no web view, about 33 MB of memory at rest.", href: "/docs/how-it-counts#memory" },
]

export function Principles() {
  return (
    <section aria-labelledby="principles" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} py-24 md:py-32`}>
        <h2 id="principles" className={SECTION_TITLE}>
          A report, not a cleaner. <span className="text-muted">You stay in charge of your files.</span>
        </h2>
        <ul className="mt-12 grid gap-3 md:grid-cols-3">
          {PRINCIPLES.map(({ title, text, href }) => (
            <li key={title}>
              <a href={href} className={CARD}>
                <span className="text-[17px] font-[510]">{title}</span>
                <span className="text-[15px] leading-6 text-muted">{text}</span>
              </a>
            </li>
          ))}
        </ul>
      </div>
    </section>
  )
}

export function FirstLaunch() {
  return (
    <section aria-labelledby="first-launch" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} grid items-center gap-8 py-24 md:grid-cols-2 md:py-32`}>
        <div>
          <h2 id="first-launch" className={SECTION_TITLE}>
            First launch
          </h2>
          <p className="mt-4 max-w-[440px] text-[15px] leading-6 text-muted">
            It isn&rsquo;t notarized yet, so macOS needs this once after you copy it to Applications.{" "}
            <a href="/docs" className="text-fg-2 transition-colors duration-100 hover:text-fg">
              The full quick start →
            </a>
          </p>
        </div>
        <CopyCommand command={site.unquarantine} />
      </div>
    </section>
  )
}

export function Closing() {
  return (
    <section aria-labelledby="closing" className="border-t border-white/[0.08]">
      <div className={`${CONTAINER} flex flex-col items-center py-24 text-center md:py-32`}>
        <h2 id="closing" className="text-[clamp(2rem,1.2rem+3.4vw,4rem)] leading-[1.05] font-[510] tracking-[-0.022em] text-balance">
          Find out where the space went
        </h2>
        <div className="mt-8 flex flex-wrap justify-center gap-3">
          <Button render={<a href="/docs" />} className={`${PRIMARY} ${LARGE}`}>
            Read the docs
          </Button>
          <Button render={<a href={site.releases} />} className={`${SECONDARY} ${LARGE}`}>
            Download for Mac
          </Button>
        </div>
      </div>
    </section>
  )
}
