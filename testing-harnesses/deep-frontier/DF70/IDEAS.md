# DF70 ideas and negatives

| id | idea / finding | evidence | status |
|---|---|---|---|
| D70-H | Async whole-object SHA-256 for authority whole reads (hasher goroutine, 3 rotating 256 KiB buffers, same EOF error) | auth4m 1 client: wall 4.28 → 3.49–3.65 ms, CPU 4.66 → 5.27–5.49 ms; text wall 3.52–3.82 vs 3.68–3.79; +512 KiB B/op; hasher SHA 0.17× slower than inline (raw/ab-prefetch-async.txt) | NEGATIVE (CPU for wall, inconsistent); revisit only for a latency-tier lane with an HTTP consumer, where network writes would also overlap |
| D70-P | Prefetch real piece misses on a persistent per-request worker instead of a goroutine per piece | after DF70 the remaining gap to prefetch-off is ~0.1–0.5 ms CPU per whole read (4 delta blob pieces); cold reads need the overlap | IDEA; measure on cold (evicted) packs first |
| D70-S | Whole authority reads are bound by the end-to-end digest (~0.70 ns/B, 65–75% of a 4 MiB read) | profiles; frame digests of windowed bodies are a second, pre-serve check | FLOOR under current verification semantics; do not remove either check |
| D70-C | CDC small ranges verify whole chunks (4 KiB range ~80 µs at 64 KiB chunks) | DF70Read cdc4m r4k | Record-format scope (restartable blocks, DF64 spans); not reconstruction |
| D64-W | `packWindows` opens per window miss | windows are opt-in (`ZEROS3_PACK_WINDOWS=1`), not on default paths | NOT TAKEN |
| D60-P | Overlap multipart completion verification with reads | `multipartReader` uses DF64 serving handles, not the reconstruction readers | OUT OF SCOPE (ingest) |
| MA45-001 | No SHA-256 accumulator for a ranged authority read | adopted | DONE |
