# MA1160: a coarse legacy payload guard keeps the long-key allocation gain

Crossed 600/1,800 native legacy JSON operations with short/long keys, four balanced rotations of stock, unguarded projection, actual-key scanner guard, and a 640-byte payload guard. All 64 timed reopens reproduced the live namespace and retained histories exactly; DF69's existing equivalence check passed. Checkpoints off, ordinary timings only, compact binary unchanged.

| Fixture | Unguarded allocation | Actual-key guard | Payload guard |
|---|---:|---:|---:|
| 600, short | 1.006× | 1.043× | **0.996×** |
| 600, long | 0.952× | 0.952× | **0.958×** |
| 1,800, short | 1.004× | 1.049× | **0.995×** |
| 1,800, long | 0.942× | 0.942× | **0.948×** |

These are paired medians and allocation ratios repeated to the shown precision across all pairs for the guarded cases. Timing is noisier, so this is a small, repeatable long-key **memory** benefit, not a speed claim. The obvious actual-key guard increases short-path bytes and allocation counts; hold it. Advance only a clean, shared-parser implementation of the 640-byte coarse guard, and recheck that consolidating the parser does not take back the measured advantage. No deployment or codec change.
