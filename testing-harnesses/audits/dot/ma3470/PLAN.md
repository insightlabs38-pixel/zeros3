# MA3470: reuse the exact delta pricer within one serial planning pass
MA3464 traced about a third of sampled whole-plan allocation to pack
compressor construction. Try one private compressor per migrator
rather than per priced object, for both newly encoded and cache
repriced deltas. Keep current-storage nil pricing unchanged, no
global sharing; exact packed-byte pricing only. Compare full native
dry delta plans on the same two pinned release workloads, counting
constructor calls. Also compare fresh/reused codec bytes after mixed
successful and abandoned compression and run genuine apply/revert
and cache-corruption checks in both native lanes.
