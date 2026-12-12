# LR648: parallel coalesced windows against DF80 recall
Pinned to `4074ce8cc838b1dfee37962979978d1adcefa1ea`. Follow-up to
LR645: four staged window workers, not four concurrent serial plans.
Each worker uses at most one 4 MiB buffer; completed files are synced
and their ordinary pack IDs verified. All 27 pairs matched pack bytes;
stock stores reopened and replayed the complete fixture.

| Layout | Delay per GET | Stock median ms | Staged median ms | GETs stock → staged |
| --- | ---: | ---: | ---: | ---: |
| Dense bundle | 0 ms | 64.61 | 102.56 | 32 → 9 |
| Dense bundle | 15 ms | 166.94 | 120.69 | 32 → 9 |
| Dense bundle | 80 ms | 844.23 | 335.63 | 32 → 9 |
| Singles | 0/15/80 ms | 21.09 / 45.48 / 185.73 | 28.98 / 53.21 / 186.10 | 8 → 8 |
| Sparse survivors | 0/15/80 ms | 17.39 / 61.56 / 260.89 | 28.37 / 68.98 / 265.90 | 9 → 9 |

Dense overfetch 24,156 B on 33,055,218 requested B. This is loopback
with injected fixed per-GET delay, three runs, staged first. The staged
arm prepares all destination files, whereas stock limits pack staging
and publishes per pack. Neither a replacement nor a latency threshold
for production. Next test: bounded ahead windows and ordinary exact
publication inside full `restore --mode local`, alternating arm order.

[WaRP (October 2026 preprint)](https://arxiv.org/html/2610.29689v1)
distinguishes aggregate work from the largest request under finite
concurrency. That distinction motivates keeping request count, wired
bytes and elapsed time separate. This experiment uses a fixed 4 MiB
cap and 4 KiB gap, not WaRP's adaptive frontier planner.

Copy this test and LR629's helper into the pinned package. Run
`go test -short -v -run '^TestLR648FourWorkerWindowGrouping$' -count=1`.
