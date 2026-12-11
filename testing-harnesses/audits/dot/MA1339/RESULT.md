# MA1339: exact sampler fallback for live copies in multiple packs

Two real, distinct raw packs share 32 valid chunks and each contains
one distinct live chunk. The planner's usage counts primary copies:
one pack counted just 8,192 B of live bytes although all 270,336 B
of live records occupy it. The existing sampler counts all live
records in a pack. Those totals are not generally interchangeable.

The tested streaming variant detects this difference before it
starts probing payloads, then uses the original index-based sample.
Eight decisions over the two packs and four budgets agreed exactly
on estimate, payload bytes and defer behavior. The first index
passes are extra work when fallback is needed. Restricting any
future fast path to pages with every raw record primary and live
is a useful conservative starting point; no product default here.
