# LR237: naïve hash-table sharding trades a peak for capacity cliffs

DF49's refcount table has a power-of-two slot array, doubles at a 50% load boundary, and separately stores dense keys/lengths/counts. Model only the four-byte slot array, not JS/Python memory, keys, probes or Go GC. Compare a flat table with 4/16/64/256 fixed hash-prefix shards, with DF49's hash mixing and unique SHA-256 identities. Stress a second distribution by deliberately biasing 30% of shard assignments. The reported temporary peak holds both arrays for each individual grow and otherwise assumes immediate reclamation, so it is not process RSS.

| SHA-256 cell | Flat retained / growth peak MiB | 64 shards retained / growth peak MiB |
|---|---:|---:|
| 262,144 | 2.000 / 3.000 | 3.062 / 3.094 |
| 1,000,000 | 8.000 / 12.000 | 8.000 / 8.062 |
| 1,048,576 | 8.000 / 12.000 | 12.250 / 12.375 |
| 1,100,000 | 16.000 / 24.000 | 16.000 / 16.125 |

At precisely 1,048,576 keys, half the shards tend to cross their boundaries before the flat table crosses its own. Steady slot memory rises 53%, and slots moved rise from ~1.05M to 1.61M. With the biased distribution at 1M, 64 shards use 10 MiB retained rather than 8 MiB. There is a real peak-saving opportunity immediately after a flat-table growth, but a naïve prefix-sharded default buys it with worse nearby resident memory. Do not build that variant into the engine.

[DySECT](https://drops.dagstuhl.de/entities/document/10.4230/LIPIcs.ESA.2017.58) uses alternate placement choices to absorb unequal subtable fill, not the rigid prefix assignment in this model. [Modern Hashing Made Simple](https://epubs.siam.org/doi/10.1137/1.9781611977936.33) separates key storage from index overhead in a dynamic analysis; the present variance is an engineering reason to price those separately. [LIT](https://link.springer.com/article/10.1007/s00778-026-00968-6) (2026, §7) measures removing old temporal partitions in place instead of rebuilding. Its proven ownership boundaries differ from DF49's shared live graph. A worthwhile next gate is balancing or elastic capacity on real graph traces **and** unchanged exact member/count proof, not a new graph format.

Run `python3 code/shard_growth.py`. All 110 modeled cells validate occupancy and checked capacity; this is a geometry result, not measured latency, CPU, retained whole graph size, or a production patch.
