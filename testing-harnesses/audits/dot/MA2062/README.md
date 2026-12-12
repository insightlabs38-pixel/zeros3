# MA2062: CPU holdout for exact dictionary writer reuse

Pinned DF80–81 `4074ce8cc838b1dfee37962979978d1adcefa1ea`.
Same narrow writer-reuse isolation as MA2056, with different ranked members,
plus the noisy nginx proxy module from the original screen. Ten distinct
release files and three policies. Seven alternating rotations of four encodes
per arm; process CPU is user + system time. All 60 envelope/layout configurations
matched exactly. The three tested policies emitted these median candidate/stock
ratios over their ten pairs:

| Policy | CPU | Wall | Allocated bytes |
|---|---:|---:|---:|
| Window-only | 0.807 | 0.925 | 0.693 |
| Three dictionaries | 0.832 | 0.872 | 0.628 |
| Full coders | 0.815 | 0.867 | 0.619 |

The earlier noisy nginx full-coders case measured 0.791 CPU and 0.851 wall,
not a reproduced slowdown. CPU improved 10/10, 8/10 and 8/10 respectively.
The patch is MA2060; these numbers are encoder-only, not service throughput.
