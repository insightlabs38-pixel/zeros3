# MA4830: exact length count and already-certified metadata

Standalone native proof. All paired 70,000-row shapes matched
the entire portable SHA/CRC, ordinary and race. The sizing
test compared all 65,536 byte pairs, 8,192 deterministic samples,
specific escapes/separators, generic fields and the separately
pre-certified UUID/digest form. First test rejected the naive
invalid UTF-8 replacement-size assumption; the corrected
prototype defers this rare input to the actual library encoder.
No stock bug is asserted.

Allocation for the pre-certified arm in ordinary was
19.74 MB→34 KB plain, 19.94 MB→0.21 MB sparse escaped,
25.97 MB→5.63 MB dense escaped. Ordinary medians were
52→29 ms plain, 36→28 ms sparse and 47→44 ms dense; the race
arm allocated less in every shape but elapsed was slightly
worse on sparse/dense. The generic arm without certified
fields cost more time. No engine or real request claim.

Only existing canonical UUID validation and lowercase digest
generation can supply the certified-field assumption. Keep
portable callers materialized and page/identity checks intact.
MA4832 tests real descriptor-only paged reads independently.
