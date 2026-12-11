# MA1365: sample page geometry before enabling raw scratch

The unchanged signed LIST API uses the tested checked reader.
It considers scratch only for pages of at least 256 objects,
a nonempty pack table, and at least six raw hot locations
among eight evenly spaced keys. Each actual record is checked
again independently; the sample is only an admission hint.

The raw 1,000-key fixture used the scratch for all 1,000 rows.
Across seven paired signed requests, median time fell from
2.42 to 1.83 ms (7/7 faster) and allocation fell from
1.175 to 0.858 MB. The guard skipped compressed,
mixed-compression, loose, and 80-key controls. All exact XML
comparisons passed. Timing in the controls remains variable,
but none gained a new per-row path.

This is scoped to large mostly raw hot pages. Next qualify a
clean independent engine patch with the original verification
and fallback, signed protocol controls and actual maintenance
overlap. No change to small or entirely nonraw page semantics.
