# 334 — actual native sustained-capacity versus short burst calibration
F28 sustained-capacity probe. Owner DF147 engine de6605d6d733d87d1abbf3f839be305e9b36b86d. One authentic 64KiB Go source block at offset1MiB, native LZRC streams exact (all timed outputs SHA-256 equal to the fully decoded reference). In this managed execution environment runtime.NumCPU=9; set GOMAXPROCS=8 for this independent test, widths 1/2/4/8. No other compile/test concurrent. Warm each independent worker and exact decode outside timed interval; first one-block-per-worker short burst, then >=750ms actual encoding, three rotated width orders. RUSAGE_SELF process CPU measured, /sys/fs/cgroup/cpu.stat not exposed, so cannot infer CFS quota or throttling metrics.

| Width | burst median blocks/s | 750ms median blocks/s | burst CPU/wall | 750ms CPU/wall |
|---:|---:|---:|---:|---:|
|1|43.33|47.10|1.017|1.014|
|2|96.88|100.60|1.900|2.005|
|4|156.27|199.06|3.555|3.981|
|8|230.16|366.42|5.905|7.894|

Single-rotation two-width burst dipped to22.96 blocks/s, wide sustained also noisy. This host's short burst substantially UNDERstates 8-worker native throughput, not the hypothesized overstatement under a short CFS period. Sustained probe exposes actual capacity but no controlled throttle lane, no foreground p99, no universal worker count. Do not automatically set maintenance workers or quote CPU quota from this result. Next compare native foreground read latency and background throughput at sustained widths on a provider whose cgroup metrics are available; actual native GOMAXPROCS/maintWorkers defaults remain. Hold, no production code.
