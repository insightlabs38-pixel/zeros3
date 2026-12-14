# LR874 · Charge immutable cache packs for real optimizer churn

Stock scoped optimizer with the supported 1 MiB budget. Real three
release members created one curl file edit, then eight libarchive
edits. Every identical-scope checked graph repeated exactly after
changes, and live objects checked out byte-exact. Observe actual tiny
D/E entries created and removed, then model complete replacement of
each changed shard with the LR873 index geometry.

| Event | Actual loose new/removed | Loose logical writes | One pack logical / block-equivalent writes | Four packs | Sixteen packs |
|---|---:|---:|---:|---:|---:|
| No edit | 0 / 0 | 0 B | 0 / 0 KiB | 0 / 0 KiB | 0 / 0 KiB |
| One edit | 3 / 0 | 354 B | 5,545 B / 8 KiB | 2,958 B / 8 KiB | 1,352 B / 12 KiB |
| Eight edits | 42 / 18 | 8,414 B | 12,471 B / 16 KiB | 12,519 B / 20 KiB | 12,568 B / 60 KiB |

A single pack paid 15.7× the application's logical bytes after
one edit, but allocated only 8 KiB per full replacement, against
12 KiB occupied by the three new loose files. Block-equivalent
figures are not measured SSD writes. With the larger edit wave,
one packed generation retained 16 KiB against 236 KiB loose;
keeping old and replacement together needed 24 KiB. More shards
were not better on this shape: they used more settled blocks and
more of the available replacement space.

No changed admission, no production mutation protocol, and no
latency claim. Try the one tiny group in an actual optimizer
readback before designing any default or broad all-entry layout.
See [recent system comparisons](SOURCES.md).
