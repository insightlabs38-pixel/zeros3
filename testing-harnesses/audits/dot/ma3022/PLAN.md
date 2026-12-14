# MA3022 · Exact one-digest shortcut in the existing ordered walk

A repeated block can occur many times under one object.
Instead of introducing a reservation heuristic, certify
that every digest on an already equal ordered list is the
same digest during the existing ordered-forward comparison.
Only then report one distinct digest and avoid the map
entirely. Preserve identity/equality/length metadata
semantics, and use MA3014 unchanged as the fallback. Compare
against fused MA3014, including high-cardinality, late
disagreement and phase-change controls. Treat a regression
on nonqualifying lanes above A/A as a hold criterion.
