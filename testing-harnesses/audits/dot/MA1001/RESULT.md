# MA1001: four independent executable symbol-parsing improvements

Baseline includes the already qualified split canonical output and streaming restart construction. Removed the unused Go-function histogram; replaced a redundant address map with an ordered walk; replaced twin hash maps with a saturating count after exact row de-duplication; and short-circuited the comparator. The independent arms and A/A are preserved in the raw receipts.

Across four stock ELF/PE fixtures, the combined parser used 42–48% less CPU and 49–51% less allocation. CPU A/A differences were 0.8–5.3%. All 168 timed groups (2,016 parses) matched the final region and symbol table; 300 deterministic symbol cohorts matched stock across all variants. All 70 native constructions matched stock root, canonical digest and complete restored bytes. Full construction allocated 4.3% less on ELF and 2.9% less on PE; timings varied substantially and do not establish a full-build speedup.

Isolated parsed allocation ratios versus stock: remove discarded histogram 0.80–0.88×; no address map 0.74–0.80×; compact duplicate count 0.88–0.90×. The short-circuit comparator alone used 18–22% less isolated parse CPU and does not change tie order. Qualify the combined changes on the pristine current pin before recommending; no format changes.
