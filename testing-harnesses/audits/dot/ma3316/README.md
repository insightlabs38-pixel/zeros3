# MA3316: Bound DF100 prune frame staging and avoid the duplicate decode

Four ordinary paired repeats on 360,000 selected rows, sized
to the real frame target. Each lane made 58 frames / 9,052
entries in the same order. These are preparation measurements,
not a filesystem or whole-command speedup.

| Frame preparation | Serialized bytes held | Allocated bytes, median | Elapsed, median |
|---|---:|---:|---:|
| Stock materialize then decode | 14,647,296 | 123.57 MB | 138.5 ms |
| Visit one frame, same decode | 253,952 | 124.15 MB | 132.0 ms |
| Visit one frame, typed validation | 253,952 | 54.999 MB | 65.8 ms |
| Stock repeat control | 14,647,296 | 122.38 MB | 134.3 ms |

Visiting alone mainly reduces concurrent serialized capacity,
not cumulative allocation. Typed validation is where most of
the allocation and preparation time goes. Held bytes exclude
the live plan and other staging buffers; they are not live RSS.
All 24 parity cases match the incumbent JSON bytes and typed
or parser error, including malformed IDs and UTF-8 normalization.
The actual checkpoint pruning cases passed ordinary/race.
[MA3322](../ma3322/PLAN.md) extends the exact producer and failure
checks before considering a clean optional patch.

[Normal](raw/focus.log) · [Race](raw/race.log)
