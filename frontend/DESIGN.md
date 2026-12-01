---
name: Keptang Contemporary Ledger
description: A precise, mobile-first financial interface.
colors:
  canvas: "#e6edf5"
  surface: "#f3f6fa"
  ink: "#203651"
  muted: "#4b607b"
  rule: "#bfcddd"
  control-border: "#6f829a"
  selection: "#2855a3"
  primary-fill: "#2855a3"
  expense: "#9a492e"
  income: "#336983"
  transfer: "#685099"
  soft: "#d5e2f5"
  income-soft: "#dae8ef"
  expense-soft: "#f4e1d9"
  transfer-soft: "#e4ddef"
  dark-canvas: "#191f2b"
  dark-surface: "#232d3d"
  dark-ink: "#f0e6d8"
  dark-muted: "#c2bbaf"
  dark-rule: "#455268"
  dark-control-border: "#8998ae"
  dark-soft: "#303f59"
  dark-income-soft: "#304453"
  dark-expense-soft: "#493832"
  dark-transfer-soft: "#413c56"
  dark-primary-fill: "#adc5f2"
  dark-selection: "#b5caf3"
  dark-expense: "#e9a783"
  dark-income: "#9fc3d6"
  dark-transfer: "#c4b3ea"
  focus: "#8b5c13"
  dark-focus: "#f3c36a"
  chart-1: "#7c4dff"
  chart-2: "#00a98f"
  chart-3: "#ff8053"
  chart-4: "#f0b429"
  chart-5: "#ec5c98"
  chart-6: "#3c9bf4"
  chart-7: "#93b83b"
  chart-8: "#31b8be"
  dark-chart-1: "#a78bff"
  dark-chart-2: "#4dcbb5"
  dark-chart-3: "#ff9b78"
  dark-chart-4: "#f5c34e"
  dark-chart-5: "#f27eaf"
  dark-chart-6: "#70b5ff"
  dark-chart-7: "#b0d35c"
  dark-chart-8: "#65d1d2"
typography:
  body:
    fontFamily: "IBM Plex Sans Thai, system-ui, sans-serif"
  metric:
    fontSize: "clamp(22px, 5.7vw, 32px)"
    fontWeight: 600
    lineHeight: 1.3
    letterSpacing: "0"
  label:
    fontSize: "12px"
rounded:
  calendar: "0"
  control: "8px"
  panel: "12px"
  sheet: "18px"
spacing:
  1: "4px"
  2: "8px"
  3: "12px"
  4: "16px"
  5: "20px"
  6: "24px"
components:
  button-primary:
    backgroundColor: "{colors.primary-fill}"
    textColor: "{colors.surface}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "44px"
  button-secondary:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    padding: "0 12px"
    height: "44px"
  field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    rounded: "{rounded.control}"
    height: "48px"
  panel:
    backgroundColor: "{colors.surface}"
    rounded: "{rounded.panel}"
  calendar-day:
    rounded: "{rounded.calendar}"
    height: "52px"
---

# Design System: Keptang Contemporary Ledger

## Overview

**Creative North Star: "Contemporary Ledger"**

A calm, precise financial tool uses cool blue-gray neutrals, restrained color, and self-hosted Thai-capable typography. Light and dark themes retain semantic color roles; tabular figures make amounts easy to compare.

**Key Characteristics:**
- Flat, ruled surfaces with compact spacing.
- Semantic color distinguishes selection and transaction types.
- Accessible controls and visible keyboard focus.

## Colors

Cool blue-gray neutrals carry the interface; indigo, terracotta, slate-blue and violet accents communicate financial meaning. Each theme has dedicated tinted surfaces for semantic icons and messages.

### Primary
- **Indigo:** selection, progress and primary actions; the fill supports contrasting action text.

### Secondary
- **Terracotta:** expenses. **Slate-blue:** income. **Violet:** transfers.

### Tertiary
- **Category chart colors:** eight dedicated categorical hues and their dark-theme counterparts identify categories consistently. They are separate from financial direction colors.

### Neutral
- **Cool blue-gray neutrals:** ink, muted text, canvas, surfaces and dividers. Dark counterparts preserve the same roles.
- **Amber focus:** keyboard focus outline, with a brighter amber in dark mode.

**The Semantic Color Rule.** Keep expense, income, transfer and selection colors tied to their respective meanings.

## Typography

**Body Font:** IBM Plex Sans Thai, system-ui, sans-serif.

The interface uses a Thai-capable sans and tabular numerals. Monthly metrics use the metric scale, with 26px at the desktop breakpoint; supporting labels commonly use 12–13px and calendar amounts use 11px. Account labels are 14px and values are 16px at weight 600.

## Layout

Spacing follows the observed 4px steps through 24px. The header is capped at 1200px with 16px side margins. The unified overview statement is capped at 1100px, with summary and accounts on the left and calendar on the right. At 700px it becomes one column ordered summary, calendar, then accounts. Read-only record detail is capped at 960px and changes from record and provenance columns to one column at 700px. The summary month and comparison selectors remain sticky above the chart and throughout the ledger, with safe-area padding and a solid ground background. Focus and ledger anchors account for the toolbar height. Overview sections use a 24px gap; weekly, goal and recent sections use 20px vertical padding without horizontal padding. The desktop goal preview keeps its intrinsic height. At 380px and below the calendar tightens its padding and day height.

## Elevation & Depth

Primary panels are flat and use surface contrast and borders for separation. The overview statement, weekly chart, goal and recent sections each use a bordered surface panel. The day sheet uses a dark translucent backdrop. Primary actions are also flat, without a shadow.

## Shapes

Calendar cells are square, controls use 8px corners, panels 12px, and the bottom sheet has 18px upper corners. Thin rules divide panels and rows.

## Components

### Buttons

Actions have a minimum 44px height. Primary actions use the indigo fill; secondary actions use the surface and a border. Keyboard focus uses a 3px amber outline with a 2px offset. Press feedback and transitions respect reduced motion. The overview action group uses three equal columns, with 14px, weight-600 labels and a minimum 44px height. The header theme control is a 44px borderless button with a transparent background at rest and on hover, retaining visible keyboard focus.

### Cards / Containers

Panels use the surface color, a thin rule and 12px corners. Overview sections use the same panel framing.

### Inputs / Fields

Fields use a surface background, border, 8px corners and a minimum 48px height. Focus changes the border and adds a soft ring; disabled and read-only fields use the ground and muted ink; disabled controls use a not-allowed cursor. Custom select uses a combobox and listbox; custom date and month pickers show Thai Buddhist Era dates while retaining ISO values. Their anchored popovers stay within a 12px viewport margin and choose space above or below. Date and month grids support arrow, Home, End, Page, Enter and Escape keys; select supports arrow keys and typeahead. Outside pointer or focus dismisses the popup; Escape closes it and returns focus without closing the containing modal. A shared form action checks native constraints before submit handlers and shows Thai inline errors, marks the field with `aria-invalid` and `aria-describedby`, then focuses and centers the field group. Error text uses semantic red `#a12830` in light mode and `#ffb4ad` in dark mode.

### Navigation

The bottom navigation spans the viewport with overview, summary, goals and settings destinations and a central 48px add action, a top border and safe-area padding. Summary remains active for record detail and editing. Add opens the global composer on main routes, including detail and summary. The current destination uses ink and bold weight; inactive destinations use muted ink.

### Weekly chart and recent records

The weekly chart uses 16px bars with 2px corner radii on transparent tracks, revealed with a clip-path driven by the shared 450ms tween. A true zero is shown as a 4px mark labelled 0. Recent records use 22px SVG income and expense tray icons or transfer arrows, with a 2.1 stroke in a transparent 32px layout box. The all-records link leads to `/summary#transactions`.

### Category composition

Income and expense tabs show one direction at a time for the selected month, defaulting to expense; transfers are excluded. The direction total appears above the chart, and its center shows the selected category, amount and percentage. A legend below the chart synchronizes selection with keyboard and pointer interaction on the arcs. The selected legend row uses the primary fill with contrasting text: light in light mode and dark in dark mode. All arcs remain centered on the same circle. The selected arc is painted last; other arcs retain their bright solid colors at 85% opacity, with a 220ms opacity transition. Keyboard focus is indicated by an amber rim following the focused arc; pointer focus does not show the rim. Decorative layers do not intercept interaction. The 650ms circular reveal and amount animation respect reduced motion. Empty, single-category and hidden-amount states remain legible. Category shares use largest-remainder rounding to total 100%.

### Calendar and day sheet

Calendar cells use a thin top rule and show daily expense; selection uses an indigo outline. Today and past dates are selectable; future dates are disabled in the calendar and weekly chart, and navigation cannot advance beyond the current month. The day sheet presents direction totals and movements, linking to read-only record detail. Detail separates the record from its provenance and links to correction; save or cancel returns to detail. Each record row links to read-only detail, with action-colored merchant text and a subtle underline; editing is available from detail. The detail toolbar has a bordered 44px back-arrow button. The ledger follows the summary charts, shares their selected month and offers a direction filter. Transfer amounts use a two-way SVG icon and a screen-reader-only Thai transfer label. The legacy `/transactions` list redirects to the summary ledger; its editor route remains available, and detail returns to the ledger.

## Do's and Don'ts

### Do:
- **Do** use tabular numerals for amounts.
- **Do** retain visible keyboard focus and reduced-motion behavior.
- **Do** use semantic colors consistently for financial categories.

### Don't:
- **Don't** use expense color to mean income or transfer.
- **Don't** replace the flat ruled panel treatment with general decorative elevation.

### Monthly comparison

The selected metric compares two months with flat horizontal bars on a shared scale. Indigo denotes the selected month and steel denotes the comparison month; labels and exact amounts accompany both. Negative net values extend left from zero. The largest expense category changes share a single scale. Hidden balances replace charts with a neutral state.
