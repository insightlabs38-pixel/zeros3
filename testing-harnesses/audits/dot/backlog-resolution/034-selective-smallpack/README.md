# Selective loose-tail small-pack economics (F38)

**Disposition: hold native candidate.** Exact DF127 baseline `16e2c0091e15e3f84b175f8d3c3f247f2bf6212c`. The existing explicit `PackSmall` flag prices a whole deferred cohort. This candidate prices a positive marginal subset, compares it with the stock whole cohort using the same record/header/footer, allocation rounding and write weight, and only chooses it when the modeled score is better. The joint placement predictor uses the same rule. No new flag, no changes when PackSmall is false. Candidate is retained under code/held.patch, not in the cumulative native patch.

The mixed 160 x 32 KiB workload gives 195 distinct loose chunks (a quarter of objects are text-like), with control arms of 1,000 tiny random, dense random and dense text objects. Each arm reopens after compact, rereads every exact object and runs deep native verification. All native ordinary/retire focused checks passed (5 each, including the exact model fixture, DF3 allocation threshold, DF126 mixed loose controls and ordinary compact cases). Both stock and experimental lab arms passed on tmpfs and ext4. The model excludes directory allocation, which is materially important.

| Mixed, PackSmall on | stock whole cohort | selective |
|---|---:|---:|
| chunks written | 195 | 79 |
| pack file bytes written | 4,497,134 | 942,533 |
| tmpfs allocated after | 5,185,536 | 5,197,824 |
| ext4 allocated after | 5,234,688 | 6,107,136 |

At migration weight 0.1, a 3,554,601-byte reduction in encoded pack output is worth ~355,460 bytes in the objective. Tmpfs retains only 12,288 more allocated bytes, so the selective policy appears attractive. Ext4 retains 872,448 additional bytes, however, more than twice that modeled benefit. One plausible explanation is partial compaction leaving occupied digest-shard directories that wholesale compaction can remove; directory allocation is absent from the individual record-price model. This run did not separately tabulate directory blocks. Do not infer that every filesystem or cohort pays. The directory contribution needs separate, exact measured accounting across populated versus emptyable shard trees, and actual read/maintenance pricing before this candidate can be accepted. Retain stock policy rather than introduce another switch. No device-write counters or full root gate.

Reproduction: use the exact baseline and three tagged lab files in code, then apply held.patch for the alternative. Build using `go test -c -tags backloglab -o smallpack.test zeros3.go zeros3_backlog_smallpack_economics_test.go zeros3_backlog_io_lab_test.go zeros3_backlog_cache_budget_lab_test.go`, run `./smallpack.test -test.v -test.run '^TestBacklogSmallPackEconomics$'` with TMPDIR on each filesystem. The independent model test is included in held.patch. All fixtures are owned and local.
