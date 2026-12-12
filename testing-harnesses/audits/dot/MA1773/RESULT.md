# MA1773: guard streaming accounting to an unchanged native manifest leaf

Pinned DF79 engine `5823528b8c2670ef6a7b602fae92f91b3bad5fd9`. [Go's WalkDir](https://pkg.go.dev/path/filepath#WalkDir) sorts entries for deterministic traversal; [File.Readdir](https://pkg.go.dev/os#File.Readdir) can stream filesystem order. Totals don't need file order when the native manifest leaf is stable. The trial checks directory identity and timestamps, keeps the original walker for nested, linked or unconfirmed layouts, and does not adopt an unordered recursive walker.

Two 4,096-file fixtures, flat and nested, seven alternating pairs per fixture. All 28 exact file count, byte and unreachable totals matched. A normal file addition during the controlled flat scan was detected and rejected; the incumbent then counted the added file precisely.

| Directory | Stock wall ms → guarded | Stock allocated bytes → guarded |
|---|---:|---:|
| Stable flat | 5.29 → 3.13 | 2,573,872 → 1,107,560 |
| Nested, falls back | 5.62 → 5.78 | 2,614,056 → 2,614,912 |

These are leaf accounting measurements on a native scratch tree, not full stats timings or a general concurrent filesystem snapshot. The normal manifest directory publishes immutable files; unusual layouts and observable changes should continue through the stock walk. No engine change in this checkpoint; MA1774 is separate qualification.

Add the Go test to pinned DF79 and run `go test -short -v -count=1 -run '^TestMA1773GuardedManifestLeafTotals$'` on Linux.
