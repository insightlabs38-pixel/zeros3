# LR600: stratified small windows improve mixed compression estimates

Same 30 native DF79 source packs and exact verified compressed staging outputs as LR599 (the original sampler reran). An independent experiment reads 16 evenly spaced raw 8 KiB windows, so at most 128 KiB per pack, and uses their per-window native compression price. Sampling does not authorize any write; the output was fully checked with the stock writer and verifier.

| Lane | Whole-record estimate / exact | Window estimate / exact | Window + 10% of raw logical bytes, capped at raw |
|---|---:|---:|---:|
| Independent | 1.00× | 1.00× | 1.00× |
| Authentic Go | 0.48–3.22× | 1.14–1.97× | 1.94–3.49× |
| Mixed | 0.045–1.51× | 0.90–1.06× | 1.04–1.19× |

Mixed median error nearly vanished, and the extreme underprediction did not repeat. Unguarded windows still underestimated five mixed packs. The optional conservative margin missed none here but badly overestimated compressible cohorts. No scheme is a hard bound. Median sampling time was ~1.15 vs 1.57 ms on source; ~0.61 vs 0.46 ms mixed. LR601 follows with independent seeds and adaptive wide windows on consistently compressible data.

Reproduce at pinned DF79 root with the LR596 corpus and ext4 **GOTMPDIR**: `go test -short -v -count=1 -run '^TestLR600WindowForecastAgainstStaging$'`.
