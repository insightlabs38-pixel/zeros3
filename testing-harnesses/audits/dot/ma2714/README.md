# MA2714: Reuse verifier hash state per worker

A worker can hold several active object SHA-256 states while its recipes
interleave. After it consumes a complete object or reports a read error,
return the hash state to a small worker-local pool, reset on reuse, and
reuse the worker's digest output buffer. Up to eight idle states per
worker; no state sharing across workers, object formats, or operations.

Six focused and six race groups passed. The local differential fixture
compares normal results and exact damage reports with unique and reused
reads, including different worker counts and budgets. Existing window,
moving-damage, logical checksum and length checks still pass.

Five paired local warm runs on one real raw pack, with 4,096 controlled
objects, each holding four small records:

| Workers | Stock → candidate allocated | Paired elapsed ratio | Faster pairs |
|---|---:|---:|---:|
| 1 | 4.13 → 3.47 MB | 0.935 | 4/5 |
| 4 | 4.15 → 3.50 MB | 1.014 | 1/5 |

Allocations improve by about 0.65 MB in both lanes. This is not a
uniform speedup; keep this separately testable, rather than assuming
it complements read-result buffering in the first bundle.

Code-only against MA2709 `181564091a87c519b101d643ddbbba4376b92c61`.
Result engine blob: `29dee2a8c66d30af5de3b5c66c74487871368cc4`.
