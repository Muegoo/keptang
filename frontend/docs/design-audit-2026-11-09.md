# Keptang design audit — 2026-11-09

## Scope and verdict

The audit covered the main Svelte routes `/`, `/summary`, `/pockets`, and `/settings`. All use a sample in-memory prototype; backend, OCR, and LINE were not checked. No P0 or P1 blocker was established by these checks. Five P2 improvements are recorded below.

The user requested installation and application of [elayadesign/ai-design-skills](https://github.com/elayadesign/ai-design-skills). `landing-page-design` and `figma-designer` were installed into the current Codex account skill directory using the official skill-installer helper with `--method git`. The default Python download failed with `CERTIFICATE_VERIFY_FAILED`; TLS validation was not disabled. The controller manually loaded the [landing-page-design skill](https://github.com/elayadesign/ai-design-skills/blob/main/skills/landing-page-design/SKILL.md) during this turn. Installed skills are available automatically on the next turn. `figma-designer` was not exercised because there was no Figma task.

The review focused on B1 typography, B2 spacing, B7 motion, B8 content, B9 states, and B10 ship. Marketing hero, proof, tagline, and conversion mechanics do not map to this finance app and are not required changes.

## Evidence

- The baseline `npm test` passed: 11 files and 57 tests. It was not rerun because app code was unchanged.
- Screenshots from a fresh isolated local Google Chrome headless session were inspected by the controller. All four main routes were inspected at 390×844 and 1440×1000; home and summary were also inspected at 320×844 and 390 dark. The composer open and invalid states and an unknown route were also checked.
- No horizontal overflow was measured in the inspected main-route viewport samples.
- Screenshots and metadata were collected in an external temporary evidence directory: PNG files with same-name JSON files, plus `extra-metadata.json` and `composer-state.json`. The evidence is temporary, not durable.
- Vite and Chrome were started for the audit and then stopped. Existing user changes were preserved.

## Findings

| ID | Priority | Finding |
|---|---|---|
| P2-01 | P2 | Summary month arrows shrink below the intended 44px width. |
| P2-02 | P2 | Some supporting Thai text and navigation labels are very small. |
| P2-03 | P2 | All main routes and the 404 share a generic document title. |
| P2-04 | P2 | No skip-to-content link was found in sampled DOMs. |
| P2-05 | P2 | The 404 lacks contextual Thai recovery guidance. |

### P2-01 — Month arrow size

The previous and next arrows measure 35.75px wide at 390 and 34px at 1440, with 44px height. In `src/routes/summary/+page.svelte:70`, the `.month-picker` flex children and minimum width allow the icon buttons, specified at 44px wide, to shrink by default. Give the buttons a fixed flex basis or minimum inline size of 44px and `flex-shrink: 0`, while keeping the picker flexible. This is a 44px comfort and design target, not an automatic WCAG 2.2 AA failure: the measured widths exceed 24px.

### P2-02 — Supporting text size

Small text includes the 10px navigation labels in `src/lib/app.css:66`, 11px calendar text below 380px in `src/lib/unslop.css:66`, 11px goal labels and status in `src/lib/unslop.css:78`–`79`, and 10px hints and footnotes in `src/routes/settings/+page.svelte:262`. Aim for at least 12px supporting text and 14px key labels, checking reflow at narrow widths. Skill B1 sets 12px as its smallest size. This finding does not assert a blanket WCAG failure.

### P2-03 — Document titles

All four routes and the 404 use `Keptang — Pocket Calendar` from `src/routes/+layout.svelte:23`. Add descriptive Thai titles per route with the brand, plus a contextual 404 title, to distinguish tabs and assistive navigation.

### P2-04 — Skip navigation

Every sampled DOM had zero skip-to-content links, and `src/lib/AppShell.svelte:195` has no main target ID or skip entry. Add a link before repeated navigation, visible on focus, pointing to an ID on main. Retain the existing main and nav landmarks. The absence is not automatically a WCAG failure because landmarks provide alternate navigation.

### P2-05 — Thai 404 recovery

The unknown `/audit-missing-page` route shows `404 / Not Found` in English without contextual Thai recovery guidance; there is no `src/routes/+error.svelte`. The shell brand and navigation remain working recovery routes, so the page is not a dead end. Add a branded Thai error page with an explanation and inline action to return to the overview, preserving the error status.

## Style alignment decisions

These are alignment decisions, not functional defects. `DESIGN.md` and `PRODUCT.md` document an intentional existing identity; do not replace it without a redesign task.

| Existing design | Skill alignment |
|---|---|
| IBM Plex Sans Thai | B1 lists Geist, Manrope, Geist Mono, and Poppins. Keep Thai coverage; do not swap automatically. |
| 26px heading metric and custom 13px sizes, without named Heading/Body/Caption mapping | Differs from the B1 type system. |
| 20px spacing | B2 excludes 20px. |
| Dark blue-gray `#191f2b` and `#232d3d` | Outside the B4 allowed neutral list. |
| Custom `Icon.svelte` | Differs from B6 icon libraries. |
| `src/lib/app.css:4` motion controls use 180ms, custom curves, and color/border/shadow transitions | Differs from B7 transform/opacity, base curve, and minimum 200ms guidance. |

B7's floating top marketing navigation does not justify replacing the bottom task navigation.

## Positive observations

The app has a coherent Thai financial ledger, informative sample badges, and a global add action visible in the first viewport. Sampled main routes had no measured horizontal overflow. Dedicated light and dark semantic tokens, 16px fields, a visible focus ring, and real inline Thai validation are present. Dialog Escape returns focus to the navigation add action (`composer-state.json`); current navigation uses `aria-current`; `AnimatedMoney` has a stable `sr-only` amount and reduced motion. Sample reset behavior is documented in `PRODUCT.md`.

## Limits

This was viewport emulation in headless Chrome, with no physical touch, gesture, on-screen keyboard, real screen reader, full contrast scan, or performance benchmarking. Screenshots cover mostly the initial viewport and do not guarantee absence of clipping throughout long pages or at 200% zoom. Invalid submission with amount 0 and a blank merchant triggered the required merchant error; other validation paths were not all tested. No valid transaction was submitted, and no OCR, helper, API, or network data mutation was exercised.

## Recommended order

Address P2-01, then P2-02, then P2-03, P2-04, and P2-05. The app UI is unchanged; this report is the only new project file. No work log was requested or created.
