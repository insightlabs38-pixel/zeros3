# MA2109: right-size scratch for exact journal binding

An ordinary 192-write native DF81 journal supplied all serialized
bytes. Compare stock, return immediately when every block hash was
already verified, size scratch to work remaining, and both changes.
The harness independently hashes every requested block, including
the final partial block, and compares every result. The counting
ReaderAt observes bytes returned from the logical native journal,
not physical disk traffic. Every lane returned the same read bytes.

| Case | Stock allocation per call | Both changes |
|---|---:|---:|
| Aligned, fully verified prefix | 1,049,248 B | 200 B |
| 532-byte unverified suffix | 1,049,459 B | 1,424 B |
| 21,012-byte small cursor, cold | 1,049,264 B | 22,448 B |
| 21,012-byte journal, six small blocks, cold | 2,099,094 B | 10,120 B |
| Empty prefix | 1,049,040 B | 40 B |

Medians of seven rotated groups; 35 checks per mode per group. The
small-buffer work is intentionally isolated and not a whole-store
startup or fsync claim. The native sealed journal branch also has a
saved SHA state; MA2112 checks that real cursor path separately.

Related boundary distinction: [LogDrive, OSDI 2026](https://www.usenix.org/system/files/osdi26-vickers.pdf)
uses a bounded uncertain tail after proven addresses. [Oxbow, OSDI
2026](https://www.usenix.org/system/files/osdi26-kim-jongyul.pdf)
separates durable foreground staging from background journaling.
Neither relaxes ZeroS3's integrity checks: this experiment changes
only allocation and work dispatch once the same verified inputs exist.
