# MA1819: normal-sized raw chunks shift carry allocation to payload buffers

Separate allocation profiles for independently generated data and official Go-source-derived 64 KiB chunks on the real exclusive wrapper after MA1815. In each fixture 576 live chunks produce 37,787,984 replacement file bytes; all six signed reopen ranges match. Whole-wrapper allocated bytes were about 88.7–89.0 MB. Native source-only profile samples are attributed across the process; their percentages are not peak RSS or exact whole-wrapper attribution.

With stacks filtered to carry, `readPackedRecord` accounts for roughly 81 MB of sampled allocation in either case. About half is replacement staging and half the final read-back gate. On this shape, avoiding temporary record-census structures is not the next bottleneck. The final gate already discards its returned byte view after verification: try worker-local scratch there first without removing any hashes or checks. Staging buffer ownership is a separate problem.

Use the attached root test with MA1815 applied, the pinned LR596 corpus and **GOTMPDIR**. Run the two subtests in separate processes, using `-test.memprofilerate=2048`, then `go tool pprof -top -alloc_space -focus=carryLivePacksOnce`.
