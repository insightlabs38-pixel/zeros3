# LR583: the cost of narrowing the exact authority-key search

Follow-up to LR582. Sort each inventory once as common input, then compare a native Go map with exact binary search routed by 8-, 12-, and 16-bit digests. Prefixes only narrow the search; every result is a complete SHA-256 comparison, including negative queries. The 2026 [modern minimal-perfect-hashing survey](https://air.unimi.it/handle/2434/1226935) describes indexing a fixed member set, but does not eliminate membership verification for nonmembers. That makes direct exact prefix search a simpler candidate here.

Three inventory sizes, three hit rates, nine interleaved four-arm rounds, 65,536 queries per cell. All individual results matched the exact unpartitioned binary-search oracle. Selected 50% hit medians, setup ms + query ms:

| Keys | Map | 8-bit | 12-bit | 16-bit |
|---|---:|---:|---:|---:|
| 32,768 | 1.76 + 1.35 | 0.024 + 8.21 | 0.064 + 4.17 | 0.39 + 1.96 |
| 524,288 | 61.21 + 4.73 | 0.416 + 21.36 | 0.448 + 14.44 | 0.93 + 9.37 |
| 1,048,576 | 146.93 + 6.64 | 0.94 + 31.04 | 0.92 + 24.71 | 1.29 + 16.03 |

A 16-bit router allocated 270,336 B in Go versus 41,985,280 B and 83,970,048 B for the larger map builds. This excludes the common already-sorted input and is allocation, not measured live heap. Using those medians, the 16-bit router trades off around 850k mixed probes for 524k keys and around 1.02M for 1.05M keys. Treat these as sensitivity points, not hard engine policy: live group scans mix record loading, request counts and memory effects differently. MA1746 found no reason to change lookup for ordinary inventories. Preserve the 16-bit approach as an ephemeral large-inventory option only, pending real scan traces and end-to-end qualification.

Reproduce with Go 1.27.0 and `go run inventory.go`. In the CSV, arm 0 is map; arms 1–3 use 8/12/16 bits.
