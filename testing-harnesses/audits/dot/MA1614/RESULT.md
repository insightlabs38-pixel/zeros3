# MA1614: multipart page workspace without format or page-layout changes

DF73/74. Native writer encodes synthetic, valid reference rosters
into the opt-in page files; subsequent calls verify existing pages.
Two independent changes: reserve exact writer capacity, and build
one immutable string per verified leaf for its fixed-size hex
digests. The reader still independently verifies each index,
leaf, row count, bound, digest, total and order. All page hashes
and round-tripped rows exact; file count and allocation unchanged.

| References | Writer alloc B per five calls | Reader alloc B per five reads | Reader allocations |
|---:|---:|---:|---:|
| 128 | 155,880 -> 90,920 | 162,608 -> 121,648 | 1,420 -> 145 |
| 1,024 | 1,227,240 -> 660,520 | 1,245,488 -> 917,808 | 10,410 -> 175 |
| 8,193 | 9,772,520 -> 5,235,560 | 9,861,408 -> 7,239,648 | 82,950 -> 1,065 |
| 32,768 | 39,049,880 -> 20,904,280 | 39,247,712 -> 28,761,952 | 331,430 -> 3,910 |

Medians across interleaved arms. Both variants target cumulative
allocation, not durable bytes. Parsed strings own only their
leaf's digest slab, not a large file body or the whole history.
Check remaining page-read workspace and real restart before
selecting the opt-in path patch.
