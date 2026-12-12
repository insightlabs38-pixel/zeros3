# LR599: existing sampled compression estimates are not hard staging prices

Pinned DF79. Thirty actual local packs across independent bytes, version-edited Go SSA source, and mixed source/random records. After native history expiry, run the existing raw-savings sampler and use its saving fraction to estimate replacement bytes. Compare against the exact file length of a native compressed pack privately staged from the same live rows. The staged output's index and all record contents were verified; temporary output was removed. Two data seeds, five cohorts each.

| Lane | Forecast / actual (range) | Median | Median payload sampled |
|---|---:|---:|---:|
| Independent data | 1.00–1.00× | 1.00× | 184 KB |
| Go source | 0.48–3.22× | 1.63× | 160 KB |
| Mixed Go / independent | 0.045–1.51× | 1.17× | 190 KB |

The 128 KiB per-pack knob is a stop-before-next-record condition, not necessarily a ceiling on the first sampled record. Especially with large records, small coverage can grossly misprice mixed packs; one predicted 103 KB and staged 2.31 MB. This does not demonstrate a correctness failure in the existing sampler's approximate compression screening. It rules it out as an unguarded allocation or staging-cap estimate. Native hard limits and full validation should remain. LR600 measures more evenly distributed windows under a smaller fixed sampling budget.

Reproduce by adding the root test at pinned DF79 and using the exact LR596 Go source tar as **LR596_CORPUS** and ext4 **GOTMPDIR**: `go test -short -v -count=1 -run '^TestLR599CompressionForecastAgainstStaging$'`.
