as-of: 2025-12-31

# R1-04: disagreeing classifications on a traded security stop the calculation

Rule 1 (ITA 39(1), 9). Decision 0005, point 6.

- **05-mech**: classification is a user input (05 Part 7 A).
- **synth**: S1 is classified capital, bought, reclassified business, then sold.

`classify` events have no date, so the engine cannot tell which trades each
classification covers. It stops with `E.R01.CLASSIFICATION_CHANGE` rather than guess.
To correct a wrong classification, reverse the old `classify` event and append the right
one. For a security that is genuinely treated differently trade by trade, use per-event
overrides.
