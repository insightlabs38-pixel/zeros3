# LR582: exact sorted membership versus a hash map

A controlled Go 1.27 microbenchmark for the sorted SHA-256 inventory that authority scans already construct. It compares a built hash map, full binary search on the same sorted array, and a 1,028 B directory of 256 prefix boundaries followed by exact binary search. The digest comparator still checks all 32 bytes and no approximation is used. Each result matched the exact oracle, individually outside the timer; four inventory sizes, three request mixes, nine interleaved triples, 65,536 lookups/cell.

Representative 50% hit medians:

| Digests | Search-only ms, map / sorted / prefix | Map creation ms / allocated bytes | Prefix creation ms |
|---|---:|---:|---:|
| 32,768 | 1.31 / 15.75 / 7.73 | 1.97 / 2,624,000 | 0.018 |
| 524,288 | 4.90 / 31.53 / 20.36 | 76.63 / 41,985,280 | 0.44 |

Map alloc counts are construction, not independently measured retained heap. The prefix directory is fixed stack storage in this harness and the sorted digest array is common input; construct-and-lookup costs will amortize differently at another query-to-inventory ratio. The moderate 32k lane still favors maps in total CPU. The half-million lane makes prefix routing plausible for scans with sparse membership probes and strict scratch limits, not a replacement for the committed group index or a storage-format proposal.

Run on an otherwise idle machine: `go run inventory.go`; compare arms only within a size and hit rate. Keys are deterministic SHA-256 digests from ordinal fixtures, not measured production request distributions.
