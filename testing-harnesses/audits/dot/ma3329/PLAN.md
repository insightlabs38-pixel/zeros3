# MA3329: Price streamed prune plus idle-memo guard in the whole command

Use one native 16-version seed per size, with 1,024 real
repeated keys built across 16 writers for ordinary measurement
and 128 real keys for race. Each lane clones that exact seed.
Time ApplyHistoryPrune including journal sync, retirement and
checkpoint (not seed or planning), alternating stock, streamed
frames, streamed frames + idle-only memo check, and stock repeat.

Require identical journal hashes, complete live and reopened
namespace dumps, frame counts, and sixteen exact signed GETs
per arm. Record allocation, GC and elapsed separately. No
combined production stamp implied by the benchmark: use
standalone verified patches unless a separate gate qualifies
the combined exact engine.
