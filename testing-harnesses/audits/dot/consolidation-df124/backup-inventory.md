# Backup inventory: one-pass field validation and bounded verification

The backup reader now validates portable pathname components in one pass and decodes canonical sizes and lowercase SHA-256 with no redundant formatting. Verification-only calls still validate every row, size, digest and component order, but carry the previous path as bytes in bounded scratch. Ordinary restore callbacks still receive an owned path string. No format, inventory hash, or staged-resume integrity check changes.

- On the 65,536-row, 6.36 MB canonical inventory screen, allocated bytes fell from 8.98 MB to 5.83 MB for path validation alone, 4.79 MB for fields alone, and 1.64 MB for both. Combined medians were 63.7 to 16.0 ms in three same-round brackets (using the mean of each pair of stock controls); independent stock brackets had lower absolute times.
- Independent six-round holdout: the combined ordinary callback parser allocated 7.41 MB vs 19.99 MB, median 32.4 vs 63.0 ms, and beat both neighboring stock samples in five rounds.
- For the verification-only path, against the same parser with a noop callback, the holdout allocated 66 KB vs 7.41 MB; median 33.6 vs 38.2 ms across the raw samples, with two strict flank wins in three noisy brackets. These are isolated reader measurements, not whole-backup latency.
- The full inventory and its checksum remain exact. Native focused tests cover managed and sealed backup, reader and local restore, path and number parity, ordering, canonical hashes, and the ordinary callback output.

[Reproduction and measured controls](backup-inventory-reproduction/README.md) · [Replay receipt](replay.log).
