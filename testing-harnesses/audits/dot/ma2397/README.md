# MA2397: clean transient windowed anchor staging

Qualify the allocation result from MA2393 as a standalone patch on the exact integrated DF84/85 source. The clean variant reuses the existing two-slice staging record and allocates only the first slice in a compact lane: no per-chunk header growth, no mode knob, and original wide-table fallback. Probe order, tags, offsets, sampling, table size and encoded layout are unchanged. Compare the exact stock envelope fingerprints for the four pilot fixtures, plus table identity across one, two and four scanner workers. Retain DF84's native engine and pool controls, race tests and both builds.


## Result

Producer-stamped source blob `2ed3ed5aa6d4274537196f9d4a4d506d3b6cee8b` on integrated DF84/85. Exact patch replay and seven focused checks passed. The narrower staging used the same earlier per-chunk slice headers, and all 12 fixture/worker cases matched stock container fingerprints, restored bytes, full table contents across worker settings, and build counters. The ordinary whole reuse test matched streamed/default/small-budget records.

The larger race sweep hit its 180-second **test timeout**; it was not a cloud interruption. The direct anchor stage and concurrent pool cases had already passed under race. Those two passes were preserved, and a separate race invocation passed frame digest memoization without replaying the completed checks; the broad timed-out race check is not counted as successful. Both CGO-free Linux builds passed, with no ARM execution. The A/B allocation measurements are from MA2393, not a new whole-process performance claim.
