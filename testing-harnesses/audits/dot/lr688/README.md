# LR688: Can the writer reuse its nested CRC32C?

[PipeBWrite, FAST '27 prepublication](https://www.usenix.org/system/files/conference/fast27/fast27spring_prepub-chen-luofan.pdf) separates critical copies from work that can safely move, and explicitly keeps fsync as a barrier. The current experiment asks a narrower question: can a trusted writer avoid a second pass over bytes whose inner CRC32C it just generated? It does not defer durability, and applies to no reader, imported frame, or externally supplied checksum.

Independent Python equality covers 72 sizes/patterns and known CRC32C. Go checks 4,096 independent frames over seven repeats, including to approximately 1 MiB. The optimized outer CRC agrees byte-for-byte with Go CRC32C over the header and complete protected payload. A writer-owned nested record with an appended little-endian CRC32C has a fixed residue. Length-dependent polynomial shifts let the outer writer reuse that residue without changing any stored bytes. This is not a recommendation to replace the complete read-side CRC.

| Inner payload (before its checksum) | Existing outer CRC | Algebraic writer CRC |
| ---: | ---: | ---: |
| 100 B | 11.2 ns | 41.0 ns |
| 500 B | 28.7 ns | 83.3 ns |
| 2 KiB | 103.5 ns | 31.4 ns |
| 8 KiB | 331.8 ns | 36.8 ns |
| 1 MiB | 43.8 µs | 34.0 ns |

Medians on the cloud x86-64 system, caches warm, zeros for runtime allocations. The CRC-only crossover is real, but most small records should keep hardware CRC; the large ratios do not describe the complete record writer. Check end-to-end framing and measured reduction before considering an opt-in or retaining the polynomial machinery.
