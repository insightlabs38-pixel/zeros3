# MA2720: Use indices for small pack candidates

Consolidation needs candidate positions, not a second copy of every
pack descriptor. Keep the indices in ascending inventory order by
tier, count already chosen packs toward the threshold as before,
and copy a descriptor only if it joins the final selection.

The differential test compares exact choices, report fields and
unchanged inputs across sizes, one to seven tier IDs and varied
thresholds. Four focused and four race groups passed, including
the original pack selection and reopen cases.

| Isolated fixture | Stock → indices allocation | Stock → indices median |
|---|---:|---:|
| 32,768 small packs, three tiers | 52.96 → 26.26 MB | 22.69 → 13.09 ms |
| 32,768 entries, many already chosen | 22.82 → 11.60 MB | 11.07 → 6.56 ms |
| No tier reaches threshold | 28.19 → 1.49 MB | 9.57 → 1.21 ms |
| 32,768 large packs (nothing to add) | 0.421 MB both | 0.31 → 0.28 ms |

Four in-process repetitions; includes copying the input selection,
not a measurement of entire repack time. No on-disk or selection-policy
change. The next ablation eliminates the index table too, by reserving
final results per tier.

Code-only against MA2709 `181564091a87c519b101d643ddbbba4376b92c61`;
result blob `4e08f2897470dc36c018d1e88eccb0ffb45ce148`.
