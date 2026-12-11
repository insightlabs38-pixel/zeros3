# MA1620: real interleaved uploads validate a four-roster replay memo

Same MA1618 page workspace in both arms. Four distinct native
page roots from actual signed opaque uploads, derived from the
FFmpeg release archive. Sixteen parts committed in repeating
four-upload order, then five interleaved pairs of journal replay
without checkpoint. Forty exact signed ListParts pages; every
part's ETag and ordered roster matched. A subsequent ordinary
completion matched the selected part's complete SHA-256 and size.

| Median reopen metric | Single last roster | Plus four bounded rosters |
|---|---:|---:|
| Page reads | 32 | 8 |
| Allocated bytes | 921,712 | 646,576 |
| Allocations | 690 | 450 |
| Process CPU | 0.959 ms | 0.441 ms |

Warm local filesystem model, small actual journal; no claim on
unique-roster histories or whole-upload latency. Use only during
replay, store only verified roots keyed by digest and size,
and cap additional rosters by reference count. No disk change.
