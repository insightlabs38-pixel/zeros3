# MA20: exact remote read and verified index memory

DF32 lines 38101–40166. Seven independent candidates selected; one authenticated index builder alternative retained but not selected. Nothing was deployed and no external object store was used.

| Path | Measured local result |
| --- | --- |
| Single ready memory-cache page | 120 to 84 ns, one allocation to zero. Multi-page, pending and missing cases use the incumbent read path. |
| All-ready prefetch | 705 to 241 ns, 176 to 64 B/op. Release its reservation synchronously; there is no fetch to start. |
| Disk-cache object name | 543 to 244 ns, 376 to 96 B/op, same canonical digest and filename across short, long and UTF-8 inputs. |
| Persistent page write scratch | 18,488 to 56 B/op and 5.88 to 3.00 µs in the warm repeated local write lane. Exact one-write page/trailer, slot CRC, accounting and file bytes; no scratch pooling for returned read pages. |
| Packed authenticated read indexes | At 8,192 entries: parsed directory extra heap 327,729 to 65,616 B/op, parse 210 to 36.7 µs, lookup 116 to 91 ns. The raw authenticated buffer and exact parser validation remain; no cache-budget increase. |
| Read-index cache LRU | At 8,192 cached identities: 9.21 µs to 52 ns per modeled resident hit, same order, victims and calibrated byte accounting. No claim that a normal service has 8,192 simultaneously hot indices. |
| Offload cohort digest | For 64 roots: 2,384 to 64 B/op and paired −23.9% wall; exact sorted identities and key. |

The blocking-table repack builder alternative emits byte-identical indexes and lowers allocation (520 to 477 KB/op) but takes 31.1% longer in the 32-record native fixture. It is not part of the selected stack.

Qualification: 22 affected tests on base and selected stack, 16 race-enabled runs, and eight focused checks with MA17 through MA20 composed.

Timing isolates local primitives. Whole store WAN, storage cloud prices and partial-read authentication are not extrapolated. See [method](METHOD.md), [reproduction](REPRODUCE.md), and [raw receipts](raw/).
