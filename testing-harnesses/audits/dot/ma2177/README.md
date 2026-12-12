# MA2177: Reuse an exactly equivalent current summary for the local report

Still run the local solver. Reuse the report only when current and local have equal selected, live, required and referenced vectors, identical byte/metadata/write totals and objective, and the plan uses neither joint placement nor survivor-weight scoring. Rename the copied report and keep global reports/search unchanged. No persistent new memo or on-disk format.

[MA2172](../ma2172/) isolated the first warm wide gain. [MA2175](../ma2175/) copied identical prepared cache state before each arm: 5–9% less allocation and 5–6% less wall time on the two warmed wide held-outs, all 84 exact plans. Narrow and cold results are mixed. [MA2176](../ma2176/) found no reliable additional time gain from a partial-probe cache and is not included.

Apply to pinned DF81 4074ce8 for engine cbb326f25d39ec5939f179b5927ccc0a99391b40. Twelve focus and ten race cases passed, as did 144 exact proof/layout comparisons, 54 exact signed responses, both Linux builds, and fresh portable application. The patch is separate from MA2160 and typed keeper MA2170.
