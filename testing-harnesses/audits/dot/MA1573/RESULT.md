# MA1573: native dictionary pricing at the actual frame width

DF71/DF72 engine `7f46a23d99a45afe261c205eeb7067023cfeaf32`.
The fresh dictionary chooser prices first-frame trials at 64 KiB
even when the cold repack requests a different width. A source shadow
uses the requested frame width for probe, scaling and trial reuse.
Four real CDC release batches, 32 records each, 36 priced
fixture/width/arm rows, all 1,152 records byte-exact on decode.
Includes paid copies of both dictionary streams and actual native,
DEFLATE, or raw per-record fallback. At 64 KiB the generalized picker
matched the original dictionary hash/stream and full totals.

| Fixture | 16 KiB incumbent total | 16 KiB width-aware total | 16 KiB no dict | Native records incumbent -> aware | 128 KiB incumbent -> aware |
|---|---:|---:|---:|---:|---:|
| curl | 700,554 | 692,866 | 745,530 | 30 -> 32 | 637,257 -> 640,797 |
| nginx | 758,440 | 722,467 | 774,597 | 16 -> 32 | 666,371 -> 666,371 |
| jq | 673,035 | 673,035 | 759,833 | 29 -> 29 | 623,056 -> 623,056 |
| libpng | 825,153 | 806,652 | 868,022 | 30 -> 30 | 752,523 -> 756,275 |

At 16 KiB the change cuts 0–4.7% paid bytes; three of four
fixtures improve, with substantial native admission recovery for
nginx. At 128 KiB two regress slightly. This is a candidate for an
explicit small-frame migration only, not a generalized default or a
latency claim. Keep cold carry selection independent until tested.
