# LR13: Who pays for a smaller signed-relay frame pool?

**Verdict: NEGATIVE_WITH_EVIDENCE for changing the default; split-process measurements materially change the diagnosis.** No engine change. Source pinned to qualified DF32 `923d85ad260e35c603cdb0a66255267dc7682605`. Seven complete primary PDFs informed the design; [source notes](SOURCES.md) distinguish what transfers from what does not. The [frozen gate](lab/FROZEN.md), [reproduction](REPRODUCE.md) and matched raw receipts are included.

| Distinct-process primary lane | Post-wave client RSS | Median wave p50 | Worst family median p95 |
|---|---:|---:|---:|
| Smaller pool vs stock | −44.9% to −46.0% | −2.9% to +8.2% | +14.7% (Go) |
| Smaller pool vs same MA23 stack | −24.5% to −25.4% | −11.6% to +4.8% | +16.2% (CPython); Kubernetes +13.8% |
| MA23 stack vs stock, original pool | −25.2% to −25.7% | −8.7% to +5.7% | all improve 10–25% here |

The pool is the exact MA23 two-class alternative. Stock one-process median latency rose 65–73% with the smaller pool, compared with −3% to +8% split. The shared treatment affects three roles' allocator pressure and changes scheduling; it overstates the deployed median penalty, not the risk to p95. Split GC cycles are 22–23 vs one with stock, four vs zero on selected; shared stock is 55–56 vs 3–4. End-of-window split RSS sums drop 20.7–20.9% stock and 8.9–9.8% selected, smaller than the client-only figures. A sum of separate high-water marks is not concurrent host peak. Idle frame capacity is not RSS.

**Match checks.** 120 timed held-out cells (72 primary plus 48 larger) account for 3,456 waves. Every cell verified signed native turns and exact paired body bytes plus destination content hashes independently after timing. Larger-geometry timings varied; one two-repeat Kubernetes ratio moved over 5×. It is not a replicable fixed-pool p95 estimate. Single loopback machine, 2+1+1 P, no WAN, three real archive families, not three deployment hosts.

**Post-hoc memory limit.** Two 48 MiB splits per family trimmed the additional selected-small RSS benefit to 13.8–15.4%. Two 96 MiB development repeats looked favorable; five new pairs per family on the next minor releases refuted the generalization: CPython p95 +30.68% at 96 MiB and +33.44% at default. The smaller pool retained ~23–25% client RSS savings. Limits apply to the client only. These are new archive releases of the same families, not independent families.

**Allocation and ownership.** A process-scoped sampled profile spans cold entry and the warm lane. MA23 removed 38.7 MiB sampled flat receive cost in stock down to 0.76 MiB selected. A 33.6 MiB initial pool allocation remains and is not one allocation per wave. The next material repeated path is HTTP's ~5 MiB sampled generic request-copy scratch. An exact `io.WriterTo` forwarding lens retained the frame's `Close` ownership and matched bytes across 18 signed cells, but did not eliminate `io.copyBuffer` (~4.7 MiB still sampled), nor produce repeatable allocation savings. Go 1.27 wraps known-length HTTP/1 request bodies in `io.LimitReader`; the forwarded method does not survive on the main body-copy path. Build activity overlapped part of this post-hoc probe, so its timing is diagnostic only. Do not switch to chunked upload or change ownership to salvage this result.

**Next:** inspect pack commit and publisher representation/scratch on the qualified source, not another GC threshold sweep.
