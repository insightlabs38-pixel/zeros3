# MA1769: hold out genuinely wide native manifests

DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`; experimental view from MA1768. Two sets of 32 actual native object revisions of the Go compiler source tar (LR581 exact input; deterministic small byte edits), one written as ZMF2 and one ZMF4. Both had loose manifest files with 5,056 native chunk rows, 158 per first manifest. Exact checked digest/length pairs and whole reports matched. Nine alternating pairs for the isolated analyzer and complete stats.

| Lane | Stock → borrowed allocated bytes | Stock → borrowed elapsed ms |
|---|---:|---:|
| ZMF2, native analyzer | 457,728 → 244,736 | 0.656 → 0.519 |
| ZMF4, native analyzer | 448,768 → 235,776 | 0.466 → 0.339 |
| ZMF2, complete stats | 608,928 → 395,936 | 0.817 → 0.712 |
| ZMF4, complete stats | 599,968 → 386,976 | 0.717 → 0.618 |

Complete stats allocated about 35% less and median wall time fell 13–14% on these wide loose fixtures. This does not contradict MA1768’s mixed timings on small, JSON or inline manifests. The first decoded backing capacities (5,928 B/5,771 B) were smaller than 158 copied digest+end rows (6,320 B), but whole-store heap residency was not measured. Continue only with the short stats pass for validated wide loose binary manifests; do not change persistent, graph or maintenance memo representations from this evidence.

Reproduce with [MA1768](../MA1768/)'s test-only engine diff, this Go test, and the original LR581 Go compiler SSA tar as `../tmp/ssa.tar` (hash in raw/input.log). `go test -short -v -count=1 -run '^TestMA1769WideNativeManifestHoldout$'` runs serially.
