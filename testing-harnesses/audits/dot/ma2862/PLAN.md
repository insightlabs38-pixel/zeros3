# MA2862 — Reuse ordered file ordinals in the final uncovered sweep

MA2857's prefix arm re-resolves every inventory entry during the
uncovered sweep. For validated sorted input, exact duplicate physical
keys are contiguous. Process one tier + name group at a time and read
the account of its last ordinal directly, preserving stock last-wins
and original uncovered order. If prefix construction fails or input
uses another arm, retain lookup-based fallback.

Compare against the already optimized fence, not just the original
maps. Use the native 4,096-pack bind corpus and dense/half/sparse
coverage. Add sorted duplicate and out-of-order duplicate controls.
Do not fold this change into an independent source patch until it
beats the fence-only arm on native boundaries.
