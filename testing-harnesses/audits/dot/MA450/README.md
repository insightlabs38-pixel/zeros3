# MA450: pre-size the new live graph from the full scan's UUID count

In closed DF49's `markLive`, the graph is already dropped on the scheduled fallback; the explicit branch with a graph returns after its audit. The ostensibly useful old-graph size hint therefore stays zero on a rebuild. The full scan already has the distinct UUID count before it starts feeding verified roots. Use it as a **capacity hint**, not as a correctness input, for the new manifest table and canonical UUID map. Leave the chunk table untouched. Wait until the first verified graph root to allocate and stay bounded.

| Baseline vs clamped v1, medians | Bytes allocated | Estimated retained graph bytes | Elapsed |
|---|---:|---:|---:|
| Native 4,096-object forced mark | 11.28→10.37 MB | 737,344→688,192 | 16.2→15.1 ms |
| 65,536 uniform roots (builder) | 41.08→22.22 MB | 10.90→10.62 MB | 42.6→28.8 ms |
| 131,072 roots sharing 4,096 chunks (builder) | 53.83→15.31 MB | 14.90→14.43 MB | 71.3→61.8 ms |
| 262,144 above the cap (builder) | 167.40→144.72 MB | 42.80→45.51 MB | 198→211 ms |

Measured in two process orders; all four native test binaries passed the full-scan graph oracle and builder per-entry counts/identity checks. Allocation means bytes allocated during operation, not peak RSS. The above-cap lane is a counterexample: clamping a hint to 131,072 causes a worse subsequent capacity-growth sequence. **Do not select v1.** A v2 deliberately leaves above-cap initialization identical to stock while retaining the matched-size hint below it. Separately test known-key growth at the load boundary. Neither experiment changes any live-graph proof, rotation or filesystem format.

Reproduce on **raw closed DF49** `a43758fb9a605e0da132f2e5d9fc9589ea12a7dc`, not the DF48 overlay. Use the included source and apply `clamped-v1.patch` only to the patched build, then `go test -count=1 -run '^(TestMA450NativeRebuildAllocation|TestMA450BuilderAllocation)$' -v`. Evidence contains the exact hashes and results. The real lane's marks compare live sets against the official DF49 oracle; bigger rows are in-memory native builder measurements, not full-store claims.
