# ZeroS3 Dot research state

- MA88 EFFECTIVE: DF40 71441eebdf2d614abc7c912fd19a150460d65c1b lines 125531–126285. Verified Zstd scratch, direct compare, and LZ4 startup separation. The bounded current-source cache, layout-only reuse and header prefill are experimental.
- Next MA89 starts at DF40 126286, native Parquet decoder through bounded worker schedule. Only advance the baseline on an explicit upstream close.
- LR52 EFFECTIVE 8b96bb8fb82f65fc7d39c5bb529688f86f274120. Publish exclusively on audit/dot.
