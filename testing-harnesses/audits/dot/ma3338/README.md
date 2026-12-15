# MA3338: Hold contiguous prefetch-index encoding

Ordinary and race matched 1,118,208 exhaustive range/cache
selections. The native encoder and served archive checks
returned exact bytes. There was no change to the engine.

The positive 3 MiB native synthetic envelopes had 24 and 26
eligible indices, each a single run. The encoded span would
retain 16 B rather than 256 B of index backing, just 240 B
per envelope. At 1 MiB, the two observed savings were 48 B
and 112 B. Both independently migrated archive deltas in this
test had no eligible frames, as did DEFLATE and random
controls. This is index backing only, not total decoder memory.

Do not select another representation now. Revisit only on
a workload with large, genuinely resident eligible lists.
DF103's binary search remains the baseline.

[Normal](raw/focus.log) · [Race](raw/race.log)
