# MA2957 · Direct three-arm sizing decision for legacy memory

Compare the retained vector, two-pass framed buffer and two-pass
direct group-buffer implementations in the same native experiment.
No chaining of timings from the earlier two-arm studies.
All 216 signed ranges, group bytes, reports and group syncs matched.

| 97-piece records | Direct sampled heap delta vs retained | Direct allocation ratio | Direct paired elapsed |
|---|---:|---:|---:|
| 512 | 1.82 MB → 0.05 MB | 0.921× (5/5 lower) | 1.249× |
| 2,048 | 7.50 MB → 0.45 MB | 0.922× (5/5) | 1.163× |
| 4,096 | 14.94 MB → 0.83 MB | 0.922× (5/5) | 0.643× |

The 4,096-record wall result moved materially across runs; direct
CPU was 1.291× stock there. Do not infer a speedup. Since the
small/medium lanes are slower and the main advantage is sampled
retained heap, keep stock as the default. MA2958 tests whether
a real tight Go memory budget gives the bounded option a useful
operating point at a larger migration size.
Replay: `bash ma2957/run.sh`, then `cd ma2957; python3 compare.py`.
