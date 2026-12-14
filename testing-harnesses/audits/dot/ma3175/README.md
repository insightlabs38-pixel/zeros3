# MA3175 · Wide restore sessions: live Go heap replicated, timing unresolved

Each fresh process opened four signed sessions over the same shape of
32,768-entry paged snapshot (96 distinct real source manifests).
All 448 signed responses per process matched their fresh descriptor
controls exactly, including misses.

| Metric | Stock | Compact | Same stock |
|---|---:|---:|---:|
| Live Go heap attributable to sessions | 23.07 MB | 12.59 MB | 23.07 MB |
| Accounting charge | 18.74 MB | 12.45 MB | 18.74 MB |
| Signed-read Go allocation | 7.732 MB | 7.749 MB | 7.732 MB |
| Signed segment wall time | 71 ms | 539 ms | 77 ms |

Closing all sessions released approximately the same live heap this
method charged as held. The measured difference was 10.48 MB (45%),
not just an accounting change. Session-open cumulative allocations
varied substantially between same-code runs. The compact signed
segment was much slower in this single three-arm observation; do
not generalize either timing or heap outside the tested fixture.
MA3179 isolates CPU/GC with six fully interleaved repetitions before
any selection. Keep the default unchanged.
