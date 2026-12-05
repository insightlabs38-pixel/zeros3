# ZeroS3 Dot research state

- LR48 closed PARTIAL: proof-bounded Brotli short replay filter retained (132 external stream comparisons and 2,700 explicit-block equivalence checks). LZ4 minimum-price trial retained but not recommended by default. Exact selective reads used fewer logical bytes for large independent frames; linked explicit storage cost generally disqualified it. See LR48/README.md, tests, receipts and two isolated patches.
- Latest explicitly closed upstream DF40: 71441eebdf2d614abc7c912fd19a150460d65c1b. DF41 active at dee108a69e13e404c82bfc2152afb2beba921a37; not used.
- Next MA80 starts at DF40 line 114778, exact Brotli dictionary and decoder. Previous contiguous close MA79 at 877fd3e1dfa5403e3f120c6444b774cd8cdc87c3. Publish only via connector on audit/dot.
