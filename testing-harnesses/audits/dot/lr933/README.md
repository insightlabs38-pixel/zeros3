# LR933: represent retained history selections by shape
[Selective Late Materialization, PVLDB 2025](https://www.vldb.org/pvldb/vol18/p4616-liu.pdf)
separates fetching costs from copies, allowing attributes to
materialize at different points. [BitEngine, PVLDB 2026](https://www.vldb.org/pvldb/vol19/p5011-athanassoulis.pdf)
switches between row IDs and bitvectors by selectivity.
ZeroS3 should not adopt persistent indexes for this narrow
planner; we price internal selection storage only.

The hosted model verifies exact ascending ordinal order for
run and bitmap representations. For 400k rows, whole-pointer
copy is 3.2 MB. A monotone cutoff can use a read-only prefix,
two clock-overlap runs take 16 nominal metadata bytes,
isolated sparse matches 25.2 KB as pointers, and dense
alternating matches 50 KB as bits vs 1.6 MB pointers.
No CRC/layout/retention policy change and no runtime claim.
MA3610 tests the simpler prefix/selected-pointer case first.
A bitmap or run view is worth native work only if copying
selected pointers still materially affects expensive plans.
