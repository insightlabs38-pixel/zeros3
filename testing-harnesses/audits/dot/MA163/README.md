# MA163: Bound physical LIST grouping to 256 result entries

Selected as a reusable patch, not landed in the engine. Probe three short
subranges per window and sort physical hints only for cold-looking,
scattered packed manifests. Return XML in the original logical order.
Single-pack and consistently warm requests use the direct path. No new wire
or disk format, no new cache, and one request-local handle as in MA162.

| Native 1,000-result page | Opens before → after (P4) | Paired P2 / P4 time |
|---|---:|---:|
| 32 interleaved packs | 979 → 128 | 0.765× / 0.754× |
| Ordered head, interleaved tail | 736 → 98 | 0.787× / 0.884× |
| Cached head, interleaved tail | 759 → 127 | 0.770× / 0.828× |
| 32 monotonic packs | 31 → 31 | 1.004× / 1.036× |
| One pack | 1 → 1 | 0.993× / 0.994× |
| Loose | 0 → 0 | 1.005× / 1.045× |
| Fully cached | 0 → 0 | 1.004× / 0.945× |

16 concurrent callers on 32 interleaved packs took 0.696× P2 with the
counter disabled and 0.766× P4 with it enabled. P4 opens fell from 15,664
to 2,048. Process CPU for a fully cached page was 1.009× at P2 in the
longer six-call samples. The whole-page LR100 preview opened fewer files
on a fully scattered page, but its prefix-only gate completely missed the
ordered or hot head cases. Smaller windows also opened more files.

A pack hint never authorizes a result. Every read re-resolves and verifies.
When a manifest is unavailable, the grouped loop stops reading records
later in logical order as soon as it knows they cannot change the first
error. It may have read later rows in that same window before knowing the
failure, but it does not read a later window. Output is buffered as before.
