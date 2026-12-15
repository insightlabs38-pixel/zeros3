# MA3850: cap selective archive work, but do not promote it

Exact normal/race across CAR1, CAR2 and TAR with each of five shapes,
cold and already decoded warm. Cold short-read logical demand stayed
near 33 KiB for CAR and 29 KiB for TAR. Warm decoded logical fetch was
zero. Dense workload used the whole-body control.

Cold scattered trace (128 small reads, only 16 KiB returned), logical
source fetch in decimal MB:

| Format | Stock whole | Intent/residence only | 1/16 cap | 1/4 cap |
|---|---:|---:|---:|---:|
| CAR1 | 2.148 | 4.547 | 2.312 | 2.692 |
| CAR2 | 2.151 | 4.593 | 2.315 | 2.695 |
| TAR | 3.886 | 14.535 | 4.296 | 4.879 |

The guard brings TAR closer to stock but cannot beat stock here. For
TAR scatter the tighter cap allocated 10.32 MB versus stock 8.16 MB and
took about 14.00 versus 8.88 ms in the five-round median. This is a
synthetic call pattern, not a measured traffic prevalence. Early full
fallback can add work even before a cap is approached in traces where
verified chunks can be reused. Keep MA3858's request-local reuse as an
independent alternative. Aggregate materialization budget, real signed
demand prevalence and concurrent work are unresolved; no default.

`python3 price.py raw/focus.log` emits medians in ns and bytes across
the four arms. The hosted proof re-read the pre-publication checkpoint
without the runner. Its 1,015,753 bytes and 9,124 paths match the exact
immutable tree blob, so phase planning can continue when detached.
