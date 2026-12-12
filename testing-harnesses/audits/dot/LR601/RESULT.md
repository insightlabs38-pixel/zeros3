# LR601: adaptive wider windows on unseen compression cohorts

Forty native DF79 pack cohorts, new seeds, pure random, real source, and two new 30%/70% mixes of random records. Fixed 16×8 KiB and adaptive windows each use at most 128 KiB of payload when run alone; the comparative receipt's combined timing includes shared initial reads and both forecasts. The native private staged output was fully verified as in LR599.

| Data | Original estimate / exact | Fixed windows / exact | Adaptive / exact |
|---|---:|---:|---:|
| Random | 1.00× | 1.00× | 1.00× |
| Source | 0.34–2.94× | 1.30–1.56× | 0.75–1.56× |
| 30% random | 0.09–1.80× | 0.96–1.31× | 0.96–1.31× |
| 70% random | 0.04–1.44× | 0.975–1.075× | 0.975–1.075× |

The adaptive pure-source median was ~1.05× rather than 1.43× fixed, but it underpredicted four of ten source packs; wider sampling added no value to the mixed lanes because it deliberately stayed on fixed windows. Use these as ranking signals, not safety bounds. Existing stage hard limit and verified replacement remain mandatory. No product patch.

Reproduce at pinned DF79 root with **LR596_CORPUS**, ext4 **GOTMPDIR**, and `go test -short -v -count=1 -run '^TestLR601AdaptiveWindowForecastHoldout$'`.
