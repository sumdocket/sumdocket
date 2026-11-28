# 0013 — Rule packs shipped: 2025 and 2026

- Status: accepted (PR #1, 2026-11-28)
- Plan question: Q16
- Kind: engine choice

## Decision

v0.1-core ships rule packs for tax years **2025 and 2026**. Two years prove the per-year
mechanism (selection by trade date at the year boundary, complete packs per year) without
boilerplate for 2020–2024.

An event whose trade date falls outside every shipped pack fails with
`E.PACK.NOT_FOUND`. There is no fallback to the nearest year.

Each pack is complete for its year even where code is shared (04 §6), and its key
includes effective-date predicates as well as the year label (05 Part 8: "a tax-year
label alone is not a complete rule-pack key").

## Authority

04 §6; 05 Part 8 (rules 1–4 core mechanics unchanged across inspected 2020–2025
snapshots).
