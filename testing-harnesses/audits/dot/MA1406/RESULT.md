# MA1406: bounded parallel full proofs before offline publication

Before publishing a multi-pack offline replacement, the experimental arm does the same full per-pack verification with at most two workers. It compares on-disk entries with the staged expectations and checks the sealed file identity again at ordinary sequential publication. No codec proof, checksum, digest or crash gate is skipped. Only the prototype prepares all proofs before the first new pack is published.

| Native paired fixture | Packs verified in parallel | Whole-repack median | Parallel faster |
|---|---:|---:|---:|
| Many small packs | 15 | 366→348 ms | 3/5 |
| Many large-record packs | 12 | 456→420 ms | 3/5 |

All 20 reopens passed deep verification and matching pack IDs and sampled objects. Allocation was effectively flat. The parallel-arm proof phase was about 20 ms and 42 ms respectively, but the original proof-only duration was not instrumented on these exact layouts, so the table does not claim speedup of this phase itself. Keep experimental and prefer deterministic buffer savings on the one-pack and ordinary paths.
