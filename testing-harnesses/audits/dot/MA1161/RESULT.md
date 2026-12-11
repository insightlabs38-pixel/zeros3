# MA1161: standalone DF70 prefetch-accounting correction

**Qualified against the integrated DF69/70 base** `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. A speculative probe that misses does not count as a lookup miss; the reader that actually owns the request-local flight records the miss while fetching. Prefetch hits can still serve inline. Hash/length checks and reconstruction bytes remain unchanged. This patch contains no typed/SST changes and is not a production merge.

- Existing native DF70 exact byte and piece-accounting test, DF69 exact namespace replay, and strict producer identity passed in normal and race. All producer keys unchanged; only the whole-source stamp regenerated. Patch reapplies at zero fuzz to the named source and matches byte-for-byte.
- [MA1158](../MA1158/RESULT.md) independently passed 16 normal and eight race repetitions against this mechanism. [MA1159](../MA1159/RESULT.md) checked warm/cold signed cost and did not show a consistent process CPU or allocation penalty in the tested cohorts.
- [LR434](../LR434/RESULT.md) shows why corrected counters can affect the *timing* of adaptive feedback even when data work matches; it does not claim an actual policy or throughput change. LR435 checks real warmed/pressure phases separately.
