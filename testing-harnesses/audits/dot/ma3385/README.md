# MA3385: qualify the empty negotiation fast path on DF104/105

MA3379 shows a large avoided allocation when a signed negotiation has
nothing missing, but mixed/dense tradeoffs for a new binary index.
Advance only the empty-reply skip; no new output keys, digest comparer
or index on nonempty replies. Preserve exact framing including EOF
validation. Validate signed cold, repeat warm, trailing corrupt input,
older protocol controls, mutation, resume and both Linux builds.

## Verified DF104/105 patch
Eight focused groups and eight under race passed, with exact
signed cold and warm negotiations, trailing-byte rejection,
directory sync, and interrupted replication in the control
suite. Both Linux builds and forward/inverse checks passed.
Only validated empty replies skip the index; nonempty membership
and outbound bytes are unchanged. MA3379's allocation receipts
are parser-level, not a whole-directory speed claim.
