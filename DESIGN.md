# Disk Scanner design

Where the design rules live:

- `docs/style/ui.md`: the look this site shares with the maintainer's other projects (tokens, type, header, footer, buttons, the landing page's section order).
- `docs/site-contract.md`: what is specific to this product's landing page and docs.
- `PRODUCT.md`: who it's for and the facts the UI must not contradict.

This file records design calls about Disk Scanner as they're made. A rule that would hold for any project doesn't belong here.

## Decisions

- 2026-11-28, result screen. Variants: Ring (radial two-ring chart beside the list), Ledger (one stacked usage bar over a dense table, Cloudflare-style), Map (two-level squarified treemap). Kept: Ledger. Picked by the agent, not the user: they said to go on without naming one, so the variant closest to TASTE.md (Cloudflare leads for app screens) won.
- 2026-11-28, landing page hero (diskscanner.zakiego.com). Variants: Stage (dark headline over a framed app screenshot), Split (light, copy beside the app in a Mac window), Bar (dark, a real scan's total and stacked bar as the hero). Kept: Bar, picked by the user.
- 2026-11-30, public site. The landing page was rebuilt in `apps/site` (Next.js and Fumadocs, per `docs/style/ui.md`), keeping the Bar hero: the real `/System/Library` scan's total, stacked bar and legend. The old page in `site/` stays live until the domain moves.
