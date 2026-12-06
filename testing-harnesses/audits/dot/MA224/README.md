# MA224: Carry the selected audit overlay forward to closed DF46

Closed DF46 at `1c8e7a66` is PARTIAL: content-lead placement and verified
carry landed; the larger layout preview is not a qualified default.
This checkpoint reconciles the cumulative audit overlay, not the DF46
experimental variant. It does not modify either development branch.

The exact three-way composition found seven overlaps. The resolution
preserves bounded native dictionary scratch with DF46's retained-dictionary
candidate, compact staged payload ownership and handle-aware reads with
verified carry in both worker paths, stable cold data/manifest separation
with DF46 family/lead helpers, and deterministic lead order with the
audit's one-open classification pass and independent apply-time
reclassification. Pooled workers clear the DF46 carry pointer on return.

Input hashes, the deterministic resolver and the zero-fuzz patch are
preserved. The selected output is
`55d839e3c4cb72c6dc1d4f134e5ced84f2516c42672f7eaf0ff1a38807cd9143`.

Native Go 1.27 passed the unmodified DF45 producer identity and all eight
unmodified DF46 tests. The regression actors cover transport/fallback,
ordinary damage refusal, deterministic layout, four interrupted publication
points, no-split consolidation and dictionary selection. The one-worker
panel independently repeated four targeted cases. No producer table
regeneration was needed. See the raw receipts and reproduction
notes for the split race pass and standalone checks.

The overlay was not run through the complete development suite. Upstream
DF46's separate full-suite numbers are not attributed to this composition.
No speedups or new storage savings are claimed for the forward merge.

Four-worker race run one passed the producer guard and seven DF46
tests before the outer wall limit (exit 124). Run two used the identical
binary and four-worker configuration: remaining DF46SelectKeep plus
DF23 disk cache restart, small LIST overlay paging, snapshot delta
and portable bundle identity all passed. Standalone build and file
vet both passed.
