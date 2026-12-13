# MA2555: scheduler-owned repeat entries preserve slot ownership

Enumerate first-use ring events and later uses served by an independent
scheduler-owned retained entry. Only the first use advances the claim
window. Values survive exactly their remaining uses, while the ring
slot is cleared before another read may claim it. Compare early,
interleaved, fully delayed and no reuse. All 5,490 reachable states
terminated without missing a retained value, overwriting a live slot,
or consuming stale readiness. Peak retained entries ranged from
zero to all nine reads, regardless of configured read-ahead width.

This is a hosted small-state model, not Go integration or RSS.
Any native follow-up should preserve the dense fallback when retaining
many values. Reproduce with `node model.js`.
