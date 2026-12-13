# MA2732: whole maintenance composite versus the exact owner base

72 interleaved applies (six pairs per lane and worker count). Both
engines emitted byte-identical report and pack-ID signatures per lane.
Every reopened retained record was read and rehashed. Setup and reopen
are excluded from the timed pass.

| Lane / workers | Elapsed ratio | CPU ratio | Allocation ratio |
|---|---:|---:|---:|
| bounded / 1 | 1.056 | 1.042 | 0.944 |
| bounded / 4 | 0.826 | 0.812 | 0.914 |
| consolidation / 1 | 0.952 | 0.890 | 0.953 |
| consolidation / 4 | 1.038 | 0.990 | 0.954 |
| raw pricing / 1 | 1.096 | 1.094 | 0.994 |
| raw pricing / 4 | 0.987 | 0.979 | 1.002 |

Ratios are paired medians. The serial raw-pricing lane fell outside both
predeclared gates, slower in five of six pairs; **do not promote the
four-patch composite unchanged**. Isolate the sampler and batching
contributions in that lane. The source-quota and consolidation controls
did not fail their gates, and these results do not erase the separate
MA2728 physical allocation reduction.
