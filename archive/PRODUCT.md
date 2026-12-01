# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

Thai individuals who record income and expenses from slips, primarily through a mobile experience.

## Product Purpose

Keptang helps people understand how much money they have now across their asset channels, alongside what they owe. Its primary measure is current total assets minus liabilities, not lifetime cumulative deposits.

## Operating Context

People capture a slip, review its details, then confirm it before it is recorded. The web experience is mobile responsive and targets LIFF compatibility on Android and iOS. Native apps are design targets, not implemented platforms.

## Capabilities and Constraints

- Show a dashboard centered on current net worth.
- Provide settings and a separate page for savings and assets across channels.
- Make adding one or more slip entries accessible from every main page. Review each draft, then validate and record the full batch together.
- Let users create, edit, and delete category memory rules in Settings for any counterparty name, income/expense type, and existing category. Rules apply to matching counterparty drafts, and existing per-draft memory and post-transaction learning remain available. Store category rules only; transactions, amounts, accounts, dates, and slip files remain sample data in page memory.
- Track cash, bank deposits, stocks, funds, and gold as assets, and include liabilities in the current total.
- Do not count transfers between a person's own accounts as new income.
- The current prototype uses sample data only. OCR and backend connectivity are outside its scope; provider sync and asset accounting details remain undecided.

## Brand Commitments

The name is Keptang. The user has pinned a sharp, minimal, numerically focused brand direction. No mascot is required.

## Evidence on Hand

The repository has demo data and existing transaction and category routes, but no slip upload flow. Any illustrative prototype must label its data as sample. It has no real financial data or provider sync.

## Product Principles

- Keep current money available visible as the highest-priority measure.
- Make asset and debt amounts transparent.
- Keep transfers between a person's own accounts from appearing as new income.
- Make mobile slip capture and review simple.
