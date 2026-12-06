# LR85: smaller preparation windows reduce foreground interference

**PROMISING in replicated native staging experiments; no engine patch selected.** Preferred build remains MA139. HATS, DiaLSM, DownForce, RESYSTANCE, and ADOC motivate isolating contention and queue granularity before adding a scheduler. This narrows the question left open by C11's mixed isolated-maintenance results.

300 shaped scheduling cells compare capacity and pacing independently. Fixed-size 16-row windows gave smaller simulated tail reductions (e.g. burst p99 .901×) than in the native pilot. Pressure detected only at the current window boundary usually changed little. The model does not fit native latency, and device/CPU interference was not decomposed.

**Primary, 135 native trials:** ordinary signed byte-verified S3 Range GETs competed on the same two logical CPUs with native packing of 896 × 64 KiB authentic slices. Compare the identical first 100 ms of intended arrivals. Fixed16 lowered p99 from **26.83 to 10.56 ms** on steady SQLite and **43.73 to 14.53 ms** on steady Go-binary input. Paired foreground p99 ratios across steady/burst and both corpora were .364–.441×; paired maintenance wall medians .948–1.105×. The sparse SQLite lane slowed maintenance 1.224×, and its foreground p99 has only 25 requests per trial. See PRIMARY.md for exact values and controls.

**Confirmation, 100 fresh trials:** add fixed32, 8 ms recent-pressure history, and one stage worker at unchanged 64-row width. Values below are median paired ratios to existing adaptive yielding.

| Corpus/shape | Fixed16 p99 / maintenance | Fixed32 p99 / maintenance | History16 p99 / maintenance | Worker1 p99 / maintenance |
|---|---:|---:|---:|---:|
| SQLite steady | .311 / .925 | 1.060 / 1.161 | .981 / 1.012 | .196 / 1.662 |
| SQLite burst | .487 / 1.098 | .869 / 1.068 | .869 / 1.212 | .353 / 2.562 |
| Go executable burst | .386 / 1.033 | .731 / 1.018 | .961 / .946 | .249 / 1.692 |
| SQLite idle | — / .976 | — / 1.017 | — / .977 | — / 1.801 |

Instantaneous pressure generally left all 14 wide windows unchanged; History16 could shrink more later windows but did not reliably improve the initial cohort. Two workers with fixed16 reduce the tail without most of the one-worker control's maintenance cost. Pure fixed32 lacks the same repeatable effect. These experiments change checkpoint opportunity and worker scheduling together; short observed yield waits are consistent with an effect from work granularity rather than a different yield limit, not a causal decomposition.

**Exactness:** every background trial writes and verifies all 896 records and produces identical pack ID per corpus. Foreground bytes and signed Range status are verified on all requests. No production/default change, no remote device claims. Next MA140 tests the existing adaptive maintenance entry, including real candidate selection/publication, mixed foreground operations, idle/default isolation and cancellation.
