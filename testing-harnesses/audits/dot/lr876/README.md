# LR876 · Sparse warm gains survive; sweeping timing stays noisy

Use the same actual LR873 frames. Six rotations of the packed and
two identical loose readers in each of two processes, with normal Go
GC and with no timed-segment GC (manual collection remains between
measurements). All 45,072 decoded replies matched exact SHA oracles.

| Lane | Packed elapsed vs loose, normal GC | Identical loose | Packed elapsed, GC off | Identical loose |
|---|---:|---:|---:|---:|
| 16-key repeats | 0.730× | 0.943× | 0.805× | 1.027× |
| 169-key sweep | 0.859× | 1.061× | 0.810× | 0.873× |

Packed sparse elapsed won all six normal-GC comparisons and five
of six with GC off. In the normal sweep, a packed round ran 6.1×
slower, and identical loose rounds varied to 3.8×. Without GC,
the sweep's duplicate loose median also improved substantially.
Hold any general sweep or optimizer timing claim. Allocation
reductions held in every pair: 6.4% sparse and 7.9% sweep. Normal
rounds completed 8–12 GCs; off rounds completed none. The test is
warm local, and the framing and compressed bytes stayed identical.
