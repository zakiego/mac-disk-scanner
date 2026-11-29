"use client"

import { Button } from "@ui-sdk/react/button"
import { useState } from "react"

// A command with a copy button.
export function CopyCommand({ command }: { command: string }) {
  const [copied, setCopied] = useState(false)
  const copy = () =>
    navigator.clipboard.writeText(command).then(() => {
      setCopied(true)
      setTimeout(() => setCopied(false), 1600)
    })

  return (
    <div className="relative rounded-xl border border-line bg-panel py-3.5 pr-14 pl-4 font-mono text-[13px] leading-[1.6] text-fg-2">
      <code className="break-all whitespace-pre-wrap">
        <span className="text-muted select-none">$ </span>
        {command}
      </code>
      <Button
        aria-label="Copy command"
        onClick={copy}
        className="absolute top-2.5 right-2.5 grid size-8 place-items-center rounded-full border border-line-2 bg-code text-fg-2 transition-[background-color,scale] duration-150 hover:bg-[#28282c] active:scale-[0.97]"
      >
        {copied ? (
          <svg viewBox="0 0 24 24" className="size-[15px] text-[#4cb782]" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <path d="M5 12.5l4.5 4.5L19 7.5" />
          </svg>
        ) : (
          <svg viewBox="0 0 24 24" className="size-[15px]" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
            <rect x="9" y="9" width="12" height="12" rx="2" />
            <path d="M5 15V5a2 2 0 0 1 2-2h10" />
          </svg>
        )}
      </Button>
      <p role="status" className="sr-only">
        {copied ? "Copied" : ""}
      </p>
    </div>
  )
}
