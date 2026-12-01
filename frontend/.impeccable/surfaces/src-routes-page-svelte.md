---
version: 1
slug: "src-routes-page-svelte"
primary_target: "src/routes/+page.svelte"
related_targets: ["src/routes/summary/+page.svelte","src/routes/pockets/+page.svelte","src/routes/settings/+page.svelte"]
---

THESIS
Pocket Calendar makes everyday money visible through an expense-first calendar while keeping the prototype honest about sample data.

OWN-WORLD
A calm personal finance companion for Mina, organized around dates and savings pockets. Build a distinct royal-blue identity with a small crafted pocket illustration, airy Apple HIG / Wise / Copilot influence, a quiet blue-led palette, crisp typography, and tactile but restrained surfaces. This is a new product surface, separate from the existing Keptang app. Light colors: canvas #F8FAFC, surface #FFFFFF, ink #0F172A, muted #64748B, blue #2563EB, income #10B981, expense #F43F5E. Dark colors: canvas #090D16, surface #131B2E, ink #F8FAFC, muted #94A3B8, blue #3B82F6.

STORY
Mina checks the month by date, sees what she spent each day, and follows savings goals across named pockets. All finance values belong to a clearly labeled sample account. A transfer is money moved between two accounts, so it is shown separately and never changes combined cash balance or income-minus-expense net.

FIRST VIEWPORT
On mobile, greet Mina, show the persistent sample-data badge and theme control, then put the balance hero with compact expense, transfer, and summary actions first, followed by the monthly expense calendar. On desktop, place the calendar at left and the balance, selected-month budget, and savings goals at right. Keep the four primary destinations—overview, summary, goals and settings—and the central add action reachable above the safe area. The summary places the ledger after its charts, sharing the selected month and providing a direction filter; whole rows link to detail. The legacy `/transactions` list redirects to `/summary#transactions`, while its editor remains available and returns to detail when opened there. Signature interaction: scan daily expense totals in a Monday-first calendar, select a day to inspect its entries and weekly context, or swipe horizontally to change month while vertical scrolling remains native.

FORM
Seed 1bac0ffb. Keep the calendar the distinct signature surface: seven Monday-first columns, daily expense totals only, adjacent-month dates, selected day, today reset, previous/next month controls, month summary link, and horizontal touch swipe. All pages derive from one in-memory dataset. Totals use exact satang arithmetic; income, expense, and transfer stay separate. Theme and hide-balance preferences work across all routes. Financial edits stay in page memory and reset on refresh; only theme may persist locally. No API, login, LIFF, database, or real profile. Use semantic CSS tokens, thin borders, rounded 20px main cards, restrained hero glow, glass only for floating navigation and add dialogs, outline SVG icons, Thai system fonts, tabular amounts, and reduced-motion support. Four complete routes: Home, Pockets, Summary, and Settings.

FINISH
unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance
