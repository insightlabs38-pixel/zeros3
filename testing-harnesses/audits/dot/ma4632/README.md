# MA4632: exact membership lookup in ordered bundle trailers

The trial first proves strict increasing offsets, then searches by
offset and still requires exact ID, offset and size. Small/sparse,
unordered and tied-offset rosters retain the legacy linear test.
4,096 deterministic model cases matched the exact legacy refusal
and first failing tuple in ordinary and race.

The signed cases included a genuine small offload bundle and three
prepared 2,048-row signed trailers (ordered, unordered and wrong
local tuple). Both arms read the full body and produced identical
proof outcomes. Isolated 4,096-row complete membership checks took
about 165.1→7.01 ms per 32 repetitions in the ordinary test. One-target
and small controls were approximately flat. This is roster scan time,
not full signed verification latency.

Hold clean integration pending the [genuine wide offload holdout](../ma4654/PLAN.md)
(not a fabricated wide trailer). Measure whether that shape occurs with
the real bundle target, pack sizes and cohort rules before choosing
any threshold or composition.
