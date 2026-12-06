# LR121: stop retaining encoded bytes after their decoded outputs own memory
The first packed GET window can own both the stored bytes and decoded output, whereas its scheduler counts logical bytes. A raw record's verified output still aliases its input buffer; a supported decoded record returns from an independent arena or allocation. In a one-use pipelined run, encoded scratch need not be retained after an all-decoded window completes. The serial reader reuses its buffers and stays unchanged.

| First planned ext4 window, whole read | Held encoded / decoded bytes before | Held after | P4 whole proof ms |
|---|---:|---:|---:|
| Raw synthetic | 9.44 / 0.00 MB | 9.44 MB | 21.82 → 20.33 |
| Highly compressible synthetic | 0.033 / 8.39 MB | 8.39 MB | 43.78 → 45.50 |
| Moderately compressed synthetic | 5.24 / 10.49 MB | 10.49 MB | 33.37 → 32.28 |
| Interleaved raw/encoded synthetic | 5.24 / 7.34 MB | 12.58 MB | 20.71 → 20.31 |
| Curl release TAR body | 2.10 / 10.49 MB | 10.49 MB | 38.48 → 38.72 |

Twelve rotated samples per cell, same packing/layout and exact SHA of complete and unaligned partial ranges. The held-byte metric counts known backing-array capacities after the first window completes and before any output is consumed; it excludes idle pooled memory, the rest of the process, and the transient decode peak. Raw and mixed runs keep their aliasing encoded windows. The real TAR is the gzip-decoded pinned LR118 curl release, repeated or truncated to the same 24 MiB budget, not an artificial all-random file. Corrected fixture setup first wrote loose chunks so requested compaction could actually build compressed packs; the earlier all-direct-raw control was not counted as compression evidence.

Early close joined queued workers and returned the stream count and charged logical bytes to zero. No change to record identity, decoded output, or fallback. Advance a conservative explicit-codec proof in MA185; don't copy raw views into new buffers without measuring the additional copy first.
