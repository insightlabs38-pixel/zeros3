# MA3894: clean wide-only reconstruction ordering
Precompute numeric layout keys and sort ordinals only for families
with at least 4,096 pieces; smaller, inconsistent or duplicated
key sets use the original sort. Exact stock-order reference on
both pin modes at 64, 4,095, 4,096 and 32,768. Production pin/delta
relayout with unchanged rank, exact ranges/whole and data validation
is exercised separately by the existing B5 suite.

No cross-cluster or locator-estimate change, new metadata or persisted
order. The initial failed check was a test-only unused import; the
candidate's existing stamp was reused on retry. Normal/race, producer,
both Linux builds and inverse are the qualification gates. MA3872
separately measured 38.35→14.42 ms in the isolated 32,768-piece
pins-apart lane, and no steady win in the small lane.

The hosted recovery proof covers an earlier immutable checkpoint
independently of the executor. All changed paths across the two
non-truncated compare windows were confined to audit scope, and
every commit had the authorized author/committer. The companion
MA3920 composes this with MA3910 without stacking regenerated stamps.
