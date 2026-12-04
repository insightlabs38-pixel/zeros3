# LR14: smaller proof payloads versus fewer sequential waits

**PROMISING for bounded request overlap; NEGATIVE_WITH_EVIDENCE for replacing conditional gzip with the tested framing.** No engine or protocol change. The [eight full papers](SOURCES.md) informed a frozen comparison against qualified DF32 (923d85ad) and the MA24 wire baseline. Full roots, edit statements, status codes and removal guards were checked against native results. No mirror removals were executed.

| Real archive path family | New framing vs native | New framing vs conditional gzip |
|---|---:|---:|
| Go | −30.75% | +3.95% |
| Kubernetes | −27.88% | +15.62% |
| CPython | −41.66% | +1.27% |
| Synthetic uncorrelated names | −25.46% | −2.98% |

Bytes are application requests plus response bodies including fixed native tag lengths, not TCP/TLS headers. Bitmaps did most of the work on sparse branch responses; front-coded string keys ranged from ~4% to ~8% median improvement on the real families, coordinate deltas only ~1–1.5%. Empty matched roots cost exactly the same. Raw candidate payloads were reversibly reconstructed byte-for-byte around the original native calls in the lab; these are not results from a deployed framing layer.

**Move, don't remove, proof work.** 42 matched held-out in-memory native transcripts, 35 nonempty, all exact. The 4.6 KB bounded caller saved one or two dependency waves for every nonempty transcript, with maximum actual extra application traffic 3,930 B. In the signed arm, five pairs per 64/256-row size × 4 edit states × 3 latency conditions yielded 120 pairs. Original 15 native requests remained 15, but 8 dependency waves became 6 for one change and 7 for eight changes. At modeled 25 ms this cut paired median time 23.6–24.8% and 12.1–12.5% respectively. One change uses 1,977→5,907 B; eight use 6,146→7,446 B. Equal-state traffic remains exactly 329 B / two parallel calls. Both peers receive only their own signed native query.

**Where not to use it.** There is no general no-delay win: the 256-row 128-change lane was +34% by paired median at zero added RTT. Sub-ms equal-state timings also vary, with unchanged bytes and call count. In the aggregate link model, the signed one-change example needs ~15.7 ms to repay extra bytes at 1 Mbit/s, 1.57 ms at 10 Mbit/s and 0.16 ms at 100 Mbit/s. Eight changes need ~10.4, 1.04 and 0.10 ms. Do not enable by default from these local tests. Real independent hosts, TLS/HTTP behavior, queue pressure, and landscape of edit densities are still untested.

**Follow-ups.** Fresh gzip overstates compressor cost. At 128 edits, reset-and-reuse gzip encoded and exactly decoded the transcript in 0.80 ms / 138 KB allocation; the specialized codecs took 0.22 ms / 269 KB. At 2,048 edits the figures are 5.17 ms / 1.57 MB versus 2.40 ms / 4.25 MB. The framed shapes use less CPU on those transcripts but increase allocation versus warm gzip and were larger on all three real path families. Do not substitute them wholesale.

Wider speculation only distinguished itself in the follow-up eight-edit cases: another wave saved for about 15.8 KB over bounded, or ~12.7 ms of payload at 10 Mbit/s. At sixteen changes, wider added no effect on these fixtures. Normal namespace turnover refused both stale tokens and a fresh signed comparison again produced exactly the same two changes. No retries or fallback weaken proof verification.

See [frozen gates](FROZEN.md), [follow-ups](FOLLOWUP.md), [reproduction](REPRODUCE.md) and the original signed timings in raw data. No new parser needs to be shipped to try overlap; the checked prototype drives the existing read-only projection API.
