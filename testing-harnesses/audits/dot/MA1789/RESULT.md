# MA1789: existing segment cohort versus one-object packs after size discovery

Isolated DF79 trial: prefill the existing reusable CDC buffer, and when a legitimate normal unknown-length signed upload reaches EOF in it, consider the engine's existing small-object segment writer. Larger rows use the MA1786 direct-pack path when eligible. Compare stock, pack-only, and new segment-or-pack mode in three rotated repeats; medium and mixed arrive in 4 KiB slices. Measure total ext4 allocation through native history expiry + GC and exact signed reopen verification.

| Lane | Stock after expiry | Pack-only after expiry | Segment-or-pack after expiry |
|---|---:|---:|---:|
| 64 small | 782,336 B | 782,336 B | 1,200,128 B |
| 64 medium | 6,037,504 B | 3,358,720 B | 25,370,624 B |
| 48 mixed | 8,544,256 B | 5,111,808 B | 9,089,024 B |

Segment mode eliminated loose files and reduced initial allocation in all three lanes, but ordinary GC did not reclaim dead records from partly live segments/sealed packs. It also raised allocated bytes during PUT, materially for both short and medium lanes; it retained a large reusable buffer across each segment handoff. That result rejects simply routing discovered short requests into today's segments by default; a separate experiment should price explicit segment repack and lifetime-aware grouping. Throughput claims are not supported by these jittery timings. No product patch.

Reproduce: MA1785 then MA1786 then this generator on disposable pinned source, gofmt, add the root test, `go test -short -v -count=1 -run '^TestMA1789UnknownLayoutLifecycle$'` with **GOTMPDIR** on ext4.
