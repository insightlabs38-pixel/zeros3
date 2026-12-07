# MA399: price plan-cache eviction units by producer and birth epoch

**Complete: native trace, storage model only.** On the MA382 overlay, collect authenticated ZPC1 frames emitted by real ZeroS3 optimizer graph runs in two deterministic fixtures. Run default, sketch discovery, an added object, warm repeat, then Locality policy. A frame's identity is filename plus SHA-256 of full wire bytes, so a rewrite is not mistaken for reuse. Mark live entries from the graph's actual used set. Keep all generations for the model, rather than selecting only what the current planner could still read.

| Broad fixture | Live loose, actual allocated | By kind, retained model | Kind and birth, retained model | Pinned dead record bytes, kind → birth |
|---|---:|---:|---:|---:|
| Initial default | 765,952 | 462,848 | 462,848 | 0 → 0 |
| Sketch switch | 221,184 | 466,944 | 24,576 | 443,346 → 0 |
| Added object | 856,064 | 516,096 | 512,000 | 19,273 → 1,181 |
| Locality switch | 856,064 | 1,003,520 | 495,616 | 508,267 → 0 |

The values above are uncapped and price native pack record/header overhead rounded to 4 KiB. Actual loose allocation comes from stat blocks; packed values are not measured allocations. Applying a 64 KiB cap to kind-only groups cuts pinned dead bytes on the last pass to 73,356 but retains 593,920 bytes in 12 files vs. 495,616 bytes in 4 files with uncapped birth+kind. Birth therefore beats simple fragmentation here. It costs 28,672 additional allocated bytes before reclamation in that pass.

This measures a keep/evict snapshot, not a cache recovery or aging implementation. Never treat that pass's unused entries as permanently useless; switching policies back can expose lost reuse. Next: materialize and unlink packs only in a disposable shadow store, check all retained lookups byte-for-byte, then add A→B→A reuse and cost-weighted selective carry-forward. No default change.

Reproduce: take MA382 overlay, copy the test into the native root, run `go test -run '^TestMA399CacheCohorts$' -count=1 -v`. See LR206 for literature and counter-hypotheses.
