# MA3379: price reuse of the bulk negotiation request's binary keys

Test three client-side changes separately: build no membership map for a
valid empty reply; build an exact binary membership index from the existing
request instead of round-tripping response digests through hex; scan the
already packed request for a singleton before considering an index. No
wire changes. Keep full SHA-256, length, framing, total, duplicate and trailing
byte validation, including duplicate mixed-case request keys (last wins).
Measure genuine signed cold/warm negotiation separately from response parsing
for 0/1/sparse/all missing. Keep only arms that do not penalize other mixes.

## Result
All 36 parser cases in three arms matched original output and error text.
Signed cold/warm/mixed requests matched exactly, in ordinary and race.

At 4,096 descriptors, the empty parsed reply fell from 256,209 B
allocated to 273 B (five microbenchmark repeats, mixed-case input).
With one miss, the direct scan fell from 256,913 to 1,073 B.
The typed full membership index allocated more at 512 misses,
441,686→559,529 B, and timing moved inconsistently on the all-missing
case. Keep neither the unconditionally typed map nor an adaptive
index as a default. MA3385 advances only the empty-reply guard.
These are parser measurements, not request latency, and the source
fixture deliberately exercised mixed case (normal clients use lowercase).
