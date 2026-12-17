# MA4736 complete: bounded ext4 grouped reads, still experimental

Read four times per sample using a sealed local raw pack against
DF121/122 `fe1f3f017942d4dcfe8c014a63dd1c8ed72c7b94`. The candidate
reuses one lazy 512 KiB buffer instead of allocating for every span.
Each record header and SHA-256 is checked. Total verified record bytes,
whole SHA-256 and MD5/ETag all matched in ordinary and race runs.
Eight rotated rounds; arms 0/3 are identical authenticated stock
scratch, 1 verifies then hashes the span, 2 fuses within the span.

| Ordinary, four reads | Stock read calls | Grouped calls | Stock alloc | Grouped alloc |
|---|---:|---:|---:|---:|
| 4 KiB | 4 | 4 | 19,616 B | 19,616 B |
| 3 MiB | 192 | 28 | 1,808,416 B | 2,097,184 B |
| 24 MiB | 1,476 | 216 | 3,946,656 B | 2,719,904 B |

Wide ordinary medians, stock/stock 264.7/262.8 ms, bounded 256.9 ms,
fused 252.5 ms. Fused beat both controls only 4/8; bounded 3/8.
Both beat the race controls 5/8 on wide. Middle allocations grew
16% normally despite the large drop in read calls. This is a read-call
and wide allocation result, not a reliable latency win or a signed
serving fast path. Mixed/compressed geometry and concurrent retirement
remain unqualified. Do not promote the grouped traversal as default.
