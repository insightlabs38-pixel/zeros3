# 137: Remote placement changes the price of references

Disposition: held pending actual placement-aware calibration (F23-I010, DF138). Owner `8c8941471b643db3f833a6246fb3f0795041c396`, single-file engine blob `93e4d6b121baf1c85a95bea369802a5ec3e09c7c`.

Two independent authentic three-version cohorts, each 2 MiB per object: historical ZeroS3 source prefixes and historical locally compiled ELF excerpts at [1 MiB,3 MiB). Source commits and complete input hashes are in the receipt. Each arm creates an ordinary native store, optionally optimizes with actual archive/hot profile, verifies offloaded pack byte counts, reopens, and checks exact 4 KiB and whole-object source bytes with empty process cache. Owned loopback S3 origin and instrumented latency wrapper, no external cloud or credentials; per GET/HEAD artificial delay 0/20 ms. Actual network concurrency and origin call counts recorded separately. These are small, controlled real-data cohorts, not fleet/provider measurements.

| Cohort | Plain remote bytes | Archive | Hot |
|---|---:|---:|---:|
| Source | 1,519,887 | 654,096 | 677,718 |
| ELF | 2,373,595 | 1,047,666 | 1,049,056 |

| Cohort, variant | Whole read GET counts, 20 ms | Whole wall ms, 20 ms |
|---|---|---|
| source plain | 3/3/5 | 42/42/229 |
| source archive | 20/19/14 | 276/262/187 |
| source hot | 19/19/14 | 256/258/166 |
| ELF plain | 2/3/3 | 64/105/62 |
| ELF archive | 11/6/17 | 161/111/261 |
| ELF hot | 6/14/20 | 217/225/307 |

Source sparse plain first two ~22 ms versus archive ~65 ms and hot ~44/64 ms. ELF sparse plain ~22/53/26 vs archive ~64/23/89 and hot ~22/75/89. GET count is not dependency-chain depth: several requests overlap and observed origin counts can differ from counters at the read boundary. No timing significance claim on individual measurements; CPU outliers appear in raw logs. The native optimized representations save ~55–57% remote bytes, but local hot pricing cannot reliably represent WAN request latency. A favorable source third-version case also prevents a simplistic declaration that unreferenced storage always wins.

Reproduce: in exact owner engine directory, copy both code files; use Go 1.27, `ZEROS3_LZRC131_ROOT` pointing to an input root containing the paths in source.sha256; run `go test zeros3.go zeros3_backlog_heat93_test.go zeros3_backlog_remote137_test.go -run '^TestBacklogRemote137(ELF)?$' -v`. Initial fixture setup errors retained: native format-3 store already had tier configuration; redundant init removed. Both final cohorts pass. No native modification.

Next: instrument placement, overlapping range/cache requests and DAG critical path; compare held-out provider latency/bandwidth classes and storage/GET cost together. Do not add a blanket depth penalty or adopt a new default on this evidence.
