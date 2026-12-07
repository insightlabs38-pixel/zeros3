# MA471: bounded owned Parquet metadata helps actual warm reads
**Strong on synthetic wide shapes; physical scratch-store forward proof pending.** A verified representation and complete codec-emitted component DAG were mounted in memory and addressed by their actual digests. The native range decoder reconstructed exact 4 KiB bytes. The measured warm route covers component lookup and exact replay, not S3/network/storage latency.

| columns | Native warmed 4 KiB median stock → cache | Allocated bytes stock → cache | Shared metadata charge |
|---|---:|---:|---:|
| 16 | timing inconclusive | 37,920 → 37,920 | no insertion |
| 128 | 103 → 37 µs | 135,840 → 26,240 | 126,556 B |
| 1,024 | 546 → 29 µs | 894,816 → 23,104 | 863,372 B |

Both orders improve for 128/1,024 columns. Narrow and cache-disabled allocation counts are unchanged. Ordinary concurrent cross-object reads and the race detector passed; small caches reject the oversized entry. Only independently owned wire and digest slices are retained. Contents are still verified through the normal component reader. This does not convert the FORMAT paper's page pruning result into a claim about arbitrary Parquet objects.

Base `d5b45e65c5db044a7a024a3bda898152311483945aa7674e0f1a837054070871`; candidate `b1ff7ebc9c7e8a4076312f00f54f4295decdfd1edae7e64283120daf386e0af5`. Generate pinned MA468 inputs, attach the corrected exact fixture test and use MA471_CANDIDATE=1 only for the candidate assertions. Run TestMA471WideRecipeCache (and -race) and BenchmarkMA471WideRecipeCache in matched process orders. The cache-disabled benchmark is not a cache-enabled first miss; the additional staged native forward probe covers that distinction.
