# MA1273: only clip short scan slabs, and reuse a warm full slab first

**Outcome: alternative standalone candidate to MA1236.** Only
128 KiB and 512 KiB slab classes qualify. Prefer an already available
full slab before warming another class; medium and wide reads use the
original pool and every read keeps the original charge. The origin
ranges, cancellation boundary, fallback and verification are unchanged.

Pinned DF69/70 `08fcb4bc81baa544ca6de6cd497847a66afe47a3`. The patch
reapplies with zero fuzz and reconstructs `9234dab13aee90ac014b35dda3722203218d9d0c42d6860de4167147706daa50` with unchanged producer
keys. Eight normal/race groups, including six actual 512 KiB clipped
slabs and two full slabs, 48 exact signed reads per mode after recall
and reopen, deep verify, seek/cancellation and active-budget coverage.
Both Linux amd64/arm64 builds pass.

[MA1271](../MA1271/RESULT.md) measured a short-only footprint gain
and about 11% extra allocation in the mixed short-first bursts. This is a short-pack candidate, not a default
change. Apply it instead of MA1236, not on top of it.
