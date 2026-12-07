# MA588: exact saved pack positions are a useful hint
The extracted original and candidate routines checked 15,360 seeded exact membership cases with same-binary aliases on two cores. Includes tier changes, duplicate names, retirement, permutations and suffix growth. Each candidate steady/append hit still tests the exact live original identity at its recorded slot; mismatch always falls back to the whole original set check.
- 256 live packs: 20–23 μs to 2.8–3.0 μs for stable and append, 21,800 B/op to zero.
- 2,048 live packs: .079–.114× CPU, 196,768 B/op to zero for stable and append.
- Full reorder preserved bytes and was .782–1.027× CPU across widths. Retired-fallback comparisons show 1.050–1.182× total CPU; at 16 packs the absolute difference is .095–.187 μs. The common-case result does not price churn frequency.
- Only extracted routines measured. MA591 tests the same exact source change above the latest snapshot composition with genuine files, locator publications, scoped retirement and matched whole graph marks. No engine selection here.
