# MA3115 — applied held-out DF94 write portfolio

Frozen stock engine `5b26f4bbe9120694084db55cb7cb761681b8af66`, MA3109
candidate `a140569351279043b5e8c90c8bf04635f7d950b9`. Go 1.27, two threads.
Five interleaved stock/portfolio/identical-stock triples across split
and unit publication; real signed bulk DELETEs, with concurrent signed
GETs in the mixed lane. All 270 signed batches match exact wire bytes,
frame counts and deletion state. All 540 archive checks matched after
reopen. Independent patch integrity qualification remains MA3109.

| Lane | Split allocated bytes | Unit allocated bytes |
| --- | ---: | ---: |
| 16 short keys | 0.945× | 1.395× |
| 128 long keys | 0.900× | 0.890× |
| 128 long keys plus GETs | 0.928× | 0.943× |

Values are median paired candidate/stock ratios. Allocations counts
fell about 1–3%, but the small unit byte result rose in 3/5 pairs and
fell in two. The split mixed GET p95 result was 1.201× versus
1.203× on identical stock; the apparent unit mixed CPU win likewise
matched identical stock. No latency or throughput claim. Keep the
validated changes as independent patches, and hold the combined default
for this frozen owner until the small-unit allocation cost is isolated
and reproduced. This is not a result for DF95/96.
