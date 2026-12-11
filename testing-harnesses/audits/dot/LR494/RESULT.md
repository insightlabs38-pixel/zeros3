# LR494: CPU headroom relieves the first-burst spike; the adaptive gate did not

Stock DF71/72 engine, the same pinned real-member cohorts as LR492, 99,328 exact signed 4 KiB reads over 64 controlled replays. The stronger first-burst metric includes all 168 requests scheduled for the first burst, even if sent late. Each active arm did identical rewrite work within its cohort; all runs verified deeply. No default or engine code changed.

| Cohort | Unpaced workers | Go limit | Scheduled first-burst p99 | First send-lag p99 | First call p99 | Repack wall |
|---|---:|---:|---:|---:|---:|---:|
| curl | 2 | 2 | 12.21 ms | 11.28 ms | 2.43 ms | 181 ms |
| curl | 2 | 4 | 2.39 ms | 1.18 ms | 1.49 ms | 184 ms |
| nginx+jq | 2 | 2 | 11.11 ms | 7.72 ms | 9.11 ms | 130 ms |
| nginx+jq | 2 | 4 | 4.37 ms | 2.05 ms | 3.02 ms | 132 ms |

Medians of per-run p99 values; components are separate percentiles, not an additive decomposition. More Go execution headroom improved scheduled first-burst p99 and send lag in 4/4 matched pairs for each cohort, with almost unchanged rewrite time. On curl the larger shift was in send lag; on nginx+jq both lag and call duration improved. This does not isolate a kernel or disk cause, especially with occasionally noisy idle controls.

At two Go threads, the existing one-worker CLI default again reduced the median first burst (curl 5.22 ms, nginx+jq 3.65 ms) at longer maintenance wall. The experimental adaptive gate recorded under 0.14 ms of median actual yielding in either cohort and did not consistently reduce first-burst p99. Fixed yielding reduced first-burst p99 versus unrestricted in 3/4 pairs per cohort, but cost roughly 68–74% more pass wall. Keep the existing worker cap and do not switch on adaptive or fixed yield on this evidence. See [method](METHOD.md), [paired metrics](summary.log), and [all native receipts](focused.log).
