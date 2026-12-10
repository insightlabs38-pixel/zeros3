# MA852: signed DF63 evidence favors stream sizing only for short ranges
**1,344 measured signed loopback requests**, twelve kind/extent shapes, seven interleaved rounds. Normal auth, status, exact range headers, lengths and content matched all fixtures. A single exact [MA851](../MA851/RESULT.md)-based binary toggled measured hint=0 vs actual production expected length. No changes to output capacity proof beyond the rebased hint.

| 4 KiB authority path | Allocated bytes ratio | CPU | Wall | Sized route |
|---|---:|---:|---:|---|
| SQLite | .197 | .826 | .819 | 8/8 visits per interval |
| CARv2 | .185 | .697 | .772 | 8/8 |
| Git | .978 | 1.041 | 1.058 | 0/8; stock fallback, negative control |

At 1 byte, SQLite and CAR allocate about .120×; at 64 KiB they are .631/.661×. **Do not generalize to whole GETs**: whole SQLite/CAR/Git paired CPU was 1.074/1.060/1.070, wall 1.071/1.096/1.115, while allocations improved less than 4%. The hint is not justified for those lanes in this qualification. Prefer a standalone port gated strictly to short partial ranges, not a whole-object hint or a new Git serving path.
[Paired summary](raw/summary.txt) and [full signed receipts](raw/signed.log).
