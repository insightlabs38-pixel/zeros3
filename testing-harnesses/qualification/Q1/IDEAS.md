# Q1 ideas not pursued (with the smallest validation that would decide them)

| Idea | Why not now | Smallest meaningful validation | Expected cost / benefit |
|---|---|---|---|
| Shard B10/B8 crash matrices by hook point into separate processes (F11 row 5) | On 4 vCPU the suite is CPU-bound once costs are fresh; B10 (304 s contended, 184 s alone) is shorter than the CPU floor (~505 s), so it is not the critical path | Split into subtests per hook, run under t1run at 4 and 8+ jobs; union of cuts must equal today's 35+? cut list | ~0 on 4 vCPU; on >= 8 cores the critical path drops to TestRepCodecSeekableRanges (~115-140 s) |
| Occurrence tiering of crash matrices (F11 row 6: first/last occurrence in normal, all in extended) | Reduces normal-lane coverage; Q1 must not | Mutation matrix over hook ordering (recovery-ordering mutants at middle occurrences) showing none escapes the tiered set; owner approval | B10+B8 ~500 CPU-s -> ~200 CPU-s; ~15% of the suite's CPU |
| Parallel cuts inside one crash-matrix test | Package-level seams (b9Grouped, authLegacyLayout) and t.Fatal from goroutines; no CPU saved | Isolation proof of every seam the cut path touches | Wall only, not CPU |
| Cache rep-IR reconstruction across a cut's exact/verify passes | It is the engine path under test (profile: ~120 of 184 CPU-s of B10 are reconstruction during reads) | Would need an engine read cache in tests, which changes what is tested | Rejected |
| FB08: a stimulus between the slow and fast links (mutant M2, link-budget term, survives) | Pre-existing coverage gap, outside Q1's contract changes | Add a 100 Mbit/s case whose choice flips when the time-budget term is removed; check M2 is killed | Small test, closes a blind spot |
| Root-cause TestBulkReplicate_ThroughStandardReverseProxy flake (~3-6% under 6-way load, also on main and DF30) | Not found in a bounded look (Q1 LEDGER L-12) | `raw/bulk_proxy_flake.txt` stress loop; capture which side closes the proxy's upstream connection | Removes the only known flaky root test |
| Race cost database refresh | Needs a full race run (~1 h+ on 4 vCPU); never filled from normal timings | `T1 race` full run with -update-costs | Race scheduling as good as normal |
| df15framing lane | Needs DF15/framing.patch, which no longer applies | Rebase the patch or retire the lane | Removes the last non-compiling tag lane |
| Seam restoration via t.Cleanup helper (F11-007, 185 sites) | Unbounded rewrite; no failure observed | A shuffle run (`-test.shuffle`) of the root suite under t1run batches | Fewer order-dependent risks |
