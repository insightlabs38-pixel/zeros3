# MA3385: qualify the empty negotiation fast path on DF104/105

MA3379 shows a large avoided allocation when a signed negotiation has
nothing missing, but mixed/dense tradeoffs for a new binary index.
Advance only the empty-reply skip; no new output keys, digest comparer
or index on nonempty replies. Preserve exact framing including EOF
validation. Validate signed cold, repeat warm, trailing corrupt input,
older protocol controls, mutation, resume and both Linux builds.
