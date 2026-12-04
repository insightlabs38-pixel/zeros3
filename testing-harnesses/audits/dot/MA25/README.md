# MA25: use the bytes already validated

**EFFECTIVE across native transfer and snapshot staging.** Six compatible runtime patches against qualified DF32 923d85ad. Protocol and disk format are identical. The report covers the projection cache through snapshot descriptor decode, not every native transfer implementation.

| Paired screen | Stock | Research candidate |
|---|---:|---:|
| Signed window, 64 distinct objects with some already present | 12.82 ms | 11.38 ms |
| Signed window, 256 distinct objects | 37.16 ms; 16.35 MB/op | 33.81 ms; 15.87 MB/op |
| 64-record native wire-length quote | 1.09 µs; 66 allocations | 0.145 µs; 0 allocations |
| 1,024 diffuse projection edits | 4.85 ms; 4.33 MB/op | 4.67 ms; 4.10 MB/op |
| Snapshot, 64 short-key entries | 37.13 KB/op | 18.82 KB/op |
| Snapshot, 1,024 short-key entries | 582 KB/op | 287 KB/op |
| Snapshot, 16,384 long-key entries | 29.75 MB/op | 23.19 MB/op |
| Snapshot, 65,536 long-key entries | 213 MB/op | 187 MB/op |

Times in the table are ratios of separate five-run medians, not improvements to Internet throughput. The paired within-repetition median confirmed the 64-distinct case (−11.23%) but not the apparent 256-distinct time win (−0.88% paired, versus −9.03% from separate medians); its robust evidence is allocation, −2.20% paired. Snapshot allocations are whole encoding operations, not persistent or post-GC memory. The two snapshots below 16k show the strongest steady allocation improvement; time for the largest long-key case changed sign between screens, so there is no general large-snapshot speed claim.

**Signed exactness:** An independent capture of all 12 native fixture combinations, 8/64/256 × shared/unique payloads × configured 10/1,000 Mbit, matched SHA-256 and length of every entire signed commit body, emitted stream bytes, unique/missing/physical counters, and canonical destination identity after ordinary signed readback. Existing regressions additionally exercise end-to-end reads and snapshot restore. The measured window changes were run together, so the 9–11% wall-clock result is not ascribed to either in isolation.

- **Proof comparison:** tiny hint multiset matching retains duplicate consumption and preserves encounter order. Use the same dense path above eight hints. The guard merge removes an entire duplicate map while retaining byte-exact mirror guard values and source-wins precedence. The sorted alternative reduced allocation more at 1,024 edits, but took ~6% longer in the first paired screen. An isolated rerun reduced the apparent one-edit combined regression from +21% to +2% by ratio of medians; paired timings still varied, +3–8% on all combined projection sizes. Guard-only reproduced the entire measured allocation saving at 128–1,024 changes. Integrate these independently only if that memory saving or the measured tiny multiset benefit matters; no claim of a whole projection speedup. The multiply-gate micro variant was unpromising on end-to-end proof timings.
- **Native transfer:** reuse the already validated typed envelope bytes, do not move the size cap across remote relay. Track only pending/credited state per digest while preserving occurrence counts under acknowledgments. Bit-width accounting removes per-frame formatting without changing signed request lengths.
- **Snapshot:** write compact JSON into the owned frame directly, strip the encoder's terminating newline and preserve every header byte/CRC. Pre-growing by entry count increased small-case allocation; the direct reserve sink did not reliably outperform the simpler buffer.
- **Unselected:** a worker-local compressed staging arena at a configured 1 Mbit link changed aggregate allocation <1% and made the 64-object lane slower in this screen. Retain the original ownership copies.

Qualification: 16 focused, 6 race-enabled and 8 cumulative MA23–25 checks passed; standalone build passed. Additional fixed-iteration large snapshot controls are preserved in raw/large-paired.tsv.
[Method](METHOD.md) · [Review map](REVIEW.tsv) · [Reproduction](REPRODUCE.md) · [Exact patch](patches/selected.stack.patch). Before integration qualify against the then-current source. No WAN, power loss, or global full root sweep was part of this audit.
