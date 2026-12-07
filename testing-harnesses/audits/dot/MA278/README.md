# MA278 complete: whole-ingest qualification for the exact Gear scan change

**EFFECTIVE in some native workloads, no new patch.** Side-by-side binaries differ only by MA276's exact Gear recurrence. Each invocation starts with an independent ext4 store, a pinned CPU pair, and the same deterministic source-like, random, or sparse-periodic corpus. Warm lanes durably stage the same content once before timing; initial lanes write to an otherwise clean bucket. The test measures input through chunk placement, then through durable root commit, and compares the digest of the entire published manifest reference sequence.

| Held-out native cell (9 rounds) | Ingest before root / stock | Through durable root / stock | A/A durable |
|---|---:|---:|---:|
| Initial random 4 MiB | .844× | .924× | .982× |
| Initial random 32 MiB | .998× | 1.011× | 1.238× |
| Initial sparse-periodic 32 MiB | .875× | .888× | .950× |
| Warm source-like 4 MiB | .972× | .990× | 1.004× |

120 discovery invocations plus 108 held-out native invocations; every paired chunk count and exact reference-sequence digest matches, plus full object SHA checks before and after publication. The warm source-like bound did not reproduce a noisy discovery slowdown. The 32 MiB random A/A varied too much to claim gain or regression. Held-out heap is essentially unchanged. Some real local durable paths improve, but the roughly 25% scanner-only gain is not a network or uniform write throughput result.

Keep MA276. No additional code or policy is being selected by this follow-up. Recheck on another architecture or authentic workload if folding this optimization into production.
