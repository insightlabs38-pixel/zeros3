# LR474: real bounded reads on deliberately key-ranked packs

Apply LR473's test-only staging order and LR472's key-order merge gate to actual local pack files; two body sizes, three tenant/history shapes, ordinary and ranked copies, two page sizes and four reader arms. The reader uses real bounded ReadAt, independently validates every record header, verified decode, digest and timestamp, and emits existing LIST order. All 432 read batches matched the stock timestamps; all stores passed deep verification.

| Ranked 1,000-key fixture | Individual → gated calls | File bytes both arms | Paired median warm wall | Gated faster |
|---|---:|---:|---:|---:|
| Interleaved tenants | 1,000→7 | 95,229 | 1.19→0.91 ms | 8/9 |
| Lexical ingest | 1,000→6 | 94,001 | 1.18→0.97 ms | 7/9 |
| Rich/history overwrite | 1,000→9 | 93,843 | 1.45→1.06 ms | 8/9 |

On ordinary packs the gate left read counts unchanged, and 100-key pages skipped it even with ranked layout. Overheads include full page-row materialisation (~166 KB allocated), so this is not a candidate to ship yet. No cold-disk or signed-response latency claim. Next retain only bounded per-window state and measure real signed pages; independently check layout durability and physical bytes after pruning and a second repack.
