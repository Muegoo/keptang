---
name: Keptang
description: Sharp, numerically focused personal finance prototype in forest green, white, and mint.
colors:
  ground: "#f5f7f8"
  surface: "#ffffff"
  ink: "#102e2b"
  primary: "#176b54"
  mint: "#e4f3ec"
  muted: "#566660"
  rule: "#dce5e0"
  expense: "#a43c32"
  debt: "#9b4c17"
  rail: "#102e2b"
  rail-ink: "#e8f5ee"
  focus: "#17785e"
typography:
  body:
    fontFamily: -apple-system, BlinkMacSystemFont, "Thonburi", "Tahoma", sans-serif
  numeric:
    fontFamily: -apple-system, BlinkMacSystemFont, "Thonburi", "Tahoma", sans-serif
    fontFeature: '"tnum" 1'
rounded:
  control: 8px
  button: 10px
  panel: 14px
  dialog: 16px
  pill: 999px
spacing:
  xs: 4px
  sm: 8px
  md: 14px
  lg: 22px
  xl: 42px
components:
  button-primary:
    backgroundColor: "{colors.primary}"
    textColor: "#ffffff"
    typography: 13px / 700
    rounded: "{rounded.button}"
    padding: 0 15px
    height: 44px
  button-secondary:
    backgroundColor: "#f4faf6"
    textColor: "#18583f"
    typography: 12px / 680
    rounded: 9px
    padding: 0 13px
    height: 44px
  field:
    backgroundColor: "{colors.surface}"
    textColor: "{colors.ink}"
    typography: 12px / 400
    rounded: "{rounded.control}"
    padding: 0 11px
    height: 44px
  active-nav:
    backgroundColor: "#21463c"
    textColor: "#ffffff"
    typography: 14px / 550
    rounded: "{rounded.button}"
    padding: 0 13px
    height: 48px
  sample-chip:
    backgroundColor: "#edf7f1"
    textColor: "#27553f"
    typography: 12px / 650
    rounded: "{rounded.pill}"
    padding: 8px 11px
---

# Design System: Keptang

## Overview

**Creative North Star: "The Forest Ledger"**

Keptang presents personal finances as a clear, current ledger. Deep forest anchors the interface; white surfaces and pale mint accents keep amounts and categories easy to scan. The visual language is sharp and minimal, with familiar app controls and tabular numerals supporting precise comparisons.

The primary measure is recorded assets minus liabilities. Treat every displayed amount as sample data and keep that status visible. This document describes the prototype in `design/index.html`, `design/styles.css`, and `design/app.js`.

**Key Characteristics:**
- Forest green, cool near-white, and pale mint form the core palette.
- Tabular numerals and strong alignment make financial values quick to compare.
- Standard responsive app navigation and controls keep the interface familiar.

## Colors

Forest ink (`#102e2b`) anchors text and the desktop rail; primary green (`#176b54`) marks actions and positive values. Cool ground (`#f5f7f8`), white surfaces, and mint (`#e4f3ec`) provide quiet contrast. Muted text and rules separate supporting information. Expense red and debt amber distinguish negative categories; use color with labels and signs, not by itself.

## Typography

**Body Font:** System sans-serif stack with Thonburi and Tahoma fallbacks.
**Label/Mono Font:** The same system stack; numeric content enables tabular figures.

### Hierarchy
- **Display** (weight 720, responsive 32–48px, line-height 1.08): lead net-worth amount.
- **Headline** (weight 700, 19–24px): page title.
- **Title** (weight 700, 15–22px): panels and page sections.
- **Body** (mostly 12–14px): rows, explanatory copy, and controls.
- **Label** (10–13px, mostly 600–700): metadata and compact field labels.

## Layout

At desktop widths, a fixed 220px forest rail sits beside a padded workspace; the main overview uses a 1.55:0.9 two-column grid with 22px gaps. At 820px and below, navigation moves to a fixed five-position bottom bar and the overview stacks. At 590px and below, workspace gutters tighten to 16px and supporting columns stack. Safe-area insets are included for mobile edges.

## Elevation & Depth

Depth comes mainly from white panels on the cool ground, thin rules, and the dark navigation rail. A single soft shadow (`0 12px 34px rgb(0 0 0 / 14%)`) lifts dialogs; keep other surfaces flat.

## Shapes

Controls use compact 8–10px corners, panels 14px, and dialogs 16px. Chips and progress tracks use pill radii. Thin cool-green borders define fields and panels; maintain generous hit areas even where labels are small.

## Components

### Buttons
- **Primary:** Forest green, white text, 44px high, 10px corners; hover deepens the green and lifts 1px.
- **Secondary:** Pale green surface, green text, fine green border, 42px base height (44px on narrow screens), 9px corners.
- **Focus:** Visible controls use a 3px green outline with 3px offset.

### Chips
- **Sample status:** Pale mint, dark green text, fine border, and a green status dot; keep “ข้อมูลตัวอย่าง” visible.

### Cards / Containers
- **Panels:** White with a 1px rule and 14px corners. Use consistent 18–24px internal padding, tightening on small screens.
- **Dialog:** White, 16px corners, clipped contents, and the system shadow; on mobile it becomes a bottom sheet.

### Inputs / Fields
- White fill, 1px muted-green border, 8px corners, 44px minimum height, and 11px horizontal padding. Focus uses the shared visible outline; validation marks invalid fields and shows inline errors.

### Navigation
- Desktop uses a 220px forest rail with pale text and a forest-toned active item. Mobile uses a fixed white five-slot bar; active destinations use primary green and the add action gets a filled green mark.

### Net-worth equation
- The expandable mint inset reveals the recorded assets-minus-liabilities calculation. Keep the relationship and its values legible together.

## Do's and Don'ts

- Do align amounts and use tabular numerals for financial comparisons.
- Do keep the sample-data label visible across the main views.
- Do preserve the net-worth equation as assets minus liabilities.
- Don't use color alone to communicate income, expense, or debt meaning.
- Don't introduce decorative motifs that compete with amounts and account labels.
