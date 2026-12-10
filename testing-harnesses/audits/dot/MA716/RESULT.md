# MA716: the checkpoint gain survives first use, with a list anomaly

Closed DF62; warmed local shared open; bounded diagnostic instrumentation. Same native packed fixture for each lane, exact namespaces and tail object, then exact first local GET and every key in the 20-item ordered listing. Five interleaved triples per history depth. Cumulative contains only open + measured GET + measured list, not validation/delay. No real HTTP, cold cache, or root suite.

| History per key | Open ratio | Journal phase ratio | Inventory phase ratio | Cumulative ratio |
|---|---:|---:|---:|---:|
| 0 | 0.618 | 0.491 | 0.895 | 0.548 |
| 3 | 0.270 | 0.161 | 0.800 | 0.330 |

Checkpoint/replay ratios versus block center; inventory variation includes run-to-run drift, not evidence of a changed pack decoder on the same inventory. Extra open allocations on current-only fixture (1.75x) remain. First GET is noisy; do not claim it faster. First listing current-only ratio was 0.029 (15 vs 603 μs marginal medians), but history-heavy listing had a split from roughly 45–49 μs to 524–825 μs on later enabled rounds. Its paired median 1.82 with range 0.14–2.42 does not establish a regression; annotate GC and change key/order controls before interpreting. Cumulative history-heavy still won in all blocks (0.283–0.425). No change to the validation rules or source outside diagnostics.
