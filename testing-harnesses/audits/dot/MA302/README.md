# MA302: Reusing the reader's already-parsed multipart digest

**Not selected.** An eight-entry single-completion ring records source digest
and absolute span only after the existing verified payload load and length
check. Exact offset/length hits avoid the second hex decode; the existing
cursor handles misses. Both Lookups and Read are called by the ingest producer.
No payload bytes or proof are retained beyond the existing verified read.

Six fixture cells × seven matched rotations × three arms; 126 exact signed
completions and exact GETs. Upload and GET are outside the timed interval.
Times below are median within-round ratios, ring/stock vs stock/stock.

| Data | Aligned | +1599 bytes |
|---|---:|---:|
| Random | 1.007 vs 1.015 | 1.004 vs 1.030 |
| Repetitive | .954 vs .968 | .987 vs 1.018 |
| Mixed | .995 vs 1.005 | 1.015 vs 1.033 |

No distinct repeatable whole-completion win beyond the control envelope.
The process-heap deltas show pool/GC noise; e.g. the repeated aligned sample
has lower observed bytes but two stock-arm medians differ by >2×. The
ring necessarily adds O(1) scratch state, not a credible allocation saving.
Unmodified source remains MA300.
