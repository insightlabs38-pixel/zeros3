# MA1772: wide binary manifest shortcut with mixed formats and live roots

Use the independently qualified MA1770 engine at the exact blob in raw/input.log. This holdout mixed 16 large native binary objects with archived versions, 512 current small JSON objects in a separate bucket, and one active ordinary signed multipart upload. It compared the existing copied row route with the wide-loose path across whole-store, large-prefix and tiny-bucket scoped reports.

All 42 complete report comparisons were exact; the separate reachability check saw 16 historical roots and one active multipart part. A signed wide-object range matched the original bytes.

| Scope | Stock → wide-row allocated bytes |
|---|---:|
| Whole store | 3,821,864 → 3,611,480 |
| Large prefix | 3,822,488 → 3,609,096 |
| Tiny bucket | 3,824,528 → 3,609,720 |

The mixed layout allocated about 5.5–5.6% less, much less than the wide-only holdout in MA1769, as expected. Timing differed across scopes; don't use this holdout to claim a scoped latency percentage. Mixed native JSON, retained history and multipart accounting stayed exact.

Apply MA1770 to DF79, add the Go test, and use the MA1769/LR581 SSA tar pinned in raw/input.log as `../tmp/ssa.tar`. Run `go test -short -v -count=1 -run '^TestMA1772ScopedStatsWithMixedManifestWidths$'`.
