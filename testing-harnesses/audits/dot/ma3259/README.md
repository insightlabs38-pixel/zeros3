# MA3259: Exact DF97/98 audit baseline

Read-only owner: `research/next` at
[`0fdbf4758`](https://github.com/insightlabs38-pixel/zeros3/commit/0fdbf475832f35958a30492e6ac991f73e5df0e1).
Reconstructed from the previous exact owner and the connector's
[three-file root delta](owner-root.patch), using no patch fuzz.

| Root file | Reconstructed Git blob |
| --- | --- |
| `zeros3.go` | `aa73397937384e88f2646b2417ef8ce3327ffb0d` |
| `zeros3_df97_test.go` | `320fd83c6783767e0995d0978a53ab3d070cca2c` |
| `zeros3_df98_test.go` | `baed5f2fdc72d2ad591aff8b40320a11d67965a0` |

All three match the owner's tree byte-for-byte. Passed 15
focused groups normally and under race: all 12 new DF97/98
groups, two adjacent DF96 probes, and producer identity.
Both Linux amd64 and arm64 binaries built. These are focused
baseline checks, not a rerun of the entire upstream suite.

No production engine edits. [MA3260](../ma3260/PLAN.md) checks
same-page hedge fan-out; [MA3261](../ma3261/PLAN.md) measures decoded
frame references outside the pass pool; [MA3262](../ma3262/PLAN.md)
tests transfer of the compact multipart scan. Older patches
remain pinned and must not be applied with their old stamps.
