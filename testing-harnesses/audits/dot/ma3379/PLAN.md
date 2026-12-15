# MA3379: price reuse of the bulk negotiation request's binary keys

Test three client-side changes separately: build no membership map for a
valid empty reply; build an exact binary membership index from the existing
request instead of round-tripping response digests through hex; scan the
already packed request for a singleton before considering an index. No
wire changes. Keep full SHA-256, length, framing, total, duplicate and trailing
byte validation, including duplicate mixed-case request keys (last wins).
Measure genuine signed cold/warm negotiation separately from response parsing
for 0/1/sparse/all missing. Keep only arms that do not penalize other mixes.
