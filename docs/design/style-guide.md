# Headhunter — Tactile Print Style Guide

Reference mood: industrial spec-sheet print (ARC robot datasheet) + flat
bold dashboard print (Base44-style Field Guide). Grainy paper, sharp
corners, flat bold color, hairline rules, uppercase mono labels.

Implemented centrally in `web/src/routes/layout.css` via Tailwind v4's
`@theme` block — pages consume the tokens/utility classes below, they
never hardcode colors or radii directly.

## Color tokens

| Token      | Hex       | Use |
|------------|-----------|-----|
| `ground`   | `#E7E4DD` | Page background (paper), always with the grain texture |
| `surface`  | `#FBFAF7` | Card/panel fill |
| `ink`      | `#15140F` | Body text, borders, hairline rules |
| `charcoal` | `#232220` | Dark panel fill (e.g. secondary nav, footers) |
| `orange`   | `#FF4714` | Primary accent — primary actions, key numbers |
| `blue`     | `#2A3BF2` | Secondary accent — links, info states |
| `green`    | `#17422B` | Positive/success state (e.g. "applied") |

Flat fills only. No gradients, no drop shadows, no translucency except
the grain texture itself (which sits at ~5% opacity, multiply blend).

## Typography

- Headlines: system sans, weight 800, tight tracking (`tracking-tight`).
  Large sizes read as bold condensed display type without needing a new
  font dependency.
- Labels/meta/data (section tags, table headers, status pills, serial-
  number-style strings): `font-mono`, uppercase, `tracking-wide`, small
  (`text-xs`), e.g. `SEARCH PROFILE`, `STATUS`, `APPLIED`.
- Body copy: system sans, weight 400–500, normal tracking.

## Shape language

- **Sharp corners everywhere.** `--radius: 0` globally; form controls
  (`@tailwindcss/forms` defaults) are reset to square in `layout.css`.
  Never add a `rounded-*` utility in app markup.
- Hairline borders (`border border-ink`, 1px) rule off sections, the
  way the spec-sheet reference grids its panels. Prefer a bordered
  panel over a shadowed card.
- Flat color blocks as accent panels (a stat, a CTA, a status pill) —
  solid fill, ink-colored text or white text depending on contrast,
  sharp corners, no shadow.
- Dotted leader lines between a label and its value in list rows
  (e.g. company name ⋯⋯⋯ salary) where it reads naturally — a detail
  from the Field Guide reference, not mandatory everywhere.

## Texture

- `bg-grain` utility (defined in `layout.css`): a fixed, full-viewport
  SVG-noise overlay at low opacity over the `ground` color, so every
  page reads as printed paper rather than a flat digital fill.

## Components

- **Button, primary:** `orange` fill, `surface`-colored (near-white)
  text, sharp corners, bold uppercase label, 1px `ink` border.
- **Button, secondary:** `surface` fill, `ink` border + text.
- **Card/panel:** `surface` fill, 1–2px `ink` border, sharp corners,
  generous padding, no shadow.
- **Status pill:** flat color fill matching state (`orange` = new/
  pending, `blue` = tailored, `green` = applied), `font-mono` uppercase
  label, sharp corners, no shadow.
- **Form input:** `surface` fill, 1px `ink` border, sharp corners,
  `font-mono` label above the field, uppercase, small.

## Do / don't

- Do: flat, bold, high-contrast, grid-ruled.
- Don't: gradients, drop shadows, rounded corners, translucent glass
  panels, soft pastel colors.
