# MA2960 · An 8 MiB prefix does not beat direct bounded regroup reliably

One compiled native ext4 harness, five interleaved repetitions,
512- and 16,384-record lanes, 64 MiB and 3 GiB Go soft limits.
Same final physical tree, reports, sync counts and 288 signed ranges.
This tests the fixed prefix, not a memory-pressure policy.

| 16k condition | Prefix elapsed vs retained | Prefix elapsed vs direct bounded | Sampled heap deltas retained / direct / prefix |
|---|---:|---:|---:|
| 64 MiB | 0.635× (5/5 lower) | 0.921× (3/5 lower) | 59.49 / 2.99 / 8.73 MB |
| 3 GiB | 1.411× (1/5 lower) | 0.906× (3/5 lower) | 59.49 / 2.99 / 8.73 MB |

At 64 MiB the prefix cut GC cycles 77→64 relative to direct and
added 1.3% cumulative allocation in every pair. The 512-record
prefix fit all moved bytes, but still had no dependable advantage
over the incumbent. For the constrained prototype keep direct
bounded regroup: no reliable enough elapsed gain to justify an
extra mode and nearly 3× as much sampled heap. The retained
default stays unchanged. Reproduce: `bash ma2960/run.sh`.
