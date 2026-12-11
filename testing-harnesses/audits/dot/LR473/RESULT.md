# LR473: explicit live-key rank across interleaved ingest

Test-only maintenance prototype on DF71/72 `7f46a23d99a45afe261c205eeb7067023cfeaf32`. Build ranks from the current namespace view (32,768-rank safety cap for this experiment), then rank current manifest records within each hot batch after codec training. Historical roots and other records retain relative order within their own groups. No change to batch membership, codec, verification or format.

| 1,000-key first page, actual offsets, modeled 16 KiB reads/128 B gap | Ordinary | Ranked | Ranked file bytes |
|---|---:|---:|---:|
| Round-robin tenant ingest | 1,000 calls | 7 | 95,904 (required exactly) |
| Lexical ingest | 997 | 7 | 100,990 (required exactly) |
| Rich metadata and overwrites | 1,000 | 7 | 100,754 (required exactly) |

Per-digest codec and lengths, aggregate pack bytes and 18,000 returned-object reads matched; all six copies passed deep verification. Maintenance one-run allocations were similar for round-robin and +0.58/+1.06 MB for lexical/overwrite; timing is exploratory, not a speedup claim. This tests first-round physical placement. It does not yet establish a CPU/latency or lifetime-storage win; next replay actual gated reads and test retention/repack after churn before any layout recommendation.
