# LR615: Dense exact membership is a different cost from retired-ID storage

[BitEngine (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p5011-athanassoulis.pdf)
treats an in-memory bitmap as an execution representation rather than just a
stored index. The transfer to ZeroS3 is a cheap exact probe on a bounded
ordinal range, not their SIMD aggregate performance or an index migration.

[SalesforceDB (CIDR 2026)](https://vldb.org/cidrdb/papers/2026/p28-arora.pdf)
distinguishes tombstone-heavy read costs from the slower process of dropping
tombstones safely. ZeroS3's generation still needs retirement and reactivation
membership; reducing comparisons during replay does not justify reclaiming IDs.

[Apache Paimon PIP-16](https://cwiki.apache.org/confluence/spaces/PAIMON/pages/288885583/PIP-16%2BIntroduce%2Bdeletion%2Bvectors%2Bfor%2Bprimary%2Bkey%2Btable)
and [Lance's format](https://lance.org/format/table/) show choices made for
exact deletion sets; flat arrays remain useful when sparse. Those designs
persist deletion vectors. In this test the ordinal bitset is transient, and
the exact ordered IDs, file digest, stage sequence and file format stay intact.

Candidate arithmetic: an N-ordinal bitset costs about N/8 bytes; storing M
32-bit IDs costs 4M bytes. At density 1/32 the two have comparable sizes,
but our bitset is additional memory because we retain the existing list.
Compare empty, sparse, dense striped and dense clustered reusable catalogs
against binary search and an exact monotone cursor, charging construction
and validating every row, live result and retired/re-activated ID.
