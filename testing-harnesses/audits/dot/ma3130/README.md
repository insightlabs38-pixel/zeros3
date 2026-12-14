# MA3130 · Check the joint-placement tail against real batch logic

Extracted the exact DF95/96 projected-byte function and
planPackBatches into a small Go oracle. Preserve the same inventory,
record prices, and order. The corrected forecast becomes a separate
pack only when the existing finalizer would do so; no change to
deferred loose tails. Used 768 mixed order/price controls plus six
cases around the two pack-size minima. All 774 matched the
independent batching replay; old pricing differed in 394 of them.

This is exact for the isolated ordered assembly model. The real
finalizer can use another locality order, choose different encodings,
or retain existing packs. This does not demonstrate lower actual
disk use or changed solver choices; MA3131 measures both.
