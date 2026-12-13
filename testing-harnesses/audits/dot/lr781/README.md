# LR781: stop allocating digest slots for empty projection banks

[Lee and Moon, PVLDB 2026](https://www.vldb.org/pvldb/vol20/p798-lee.pdf),
separate authenticated identity from storage placement for a different
trie. [Jellyfish](https://developers.diem.com/docs/technical-papers/jellyfish-merkle-tree-paper/)
gives practical examples of sparse Merkle node layout, and
[Undine, ePrint 2026](https://eprint.iacr.org/2026/2834) packs overlapping
paths for a separate private-retrieval workload. None of these requires
changing ZeroS3 hashes, width, proof bytes, or update semantics.

ZeroS3's projection tree reserves 2,236,960 bytes solely for digest
arrays, including empty scopes. Model exact ZeroS3 leaf positions on
authentic CMake, curl, and nginx archive paths (sorted prefix cohorts, not
representative tenants). Compare the stock dense arrays, sparse 16-child
banks, and a per-node sparse lower bound, all with the same dense cutover.

At 12 keys the banked arenas need 20.5–21.0 KB of digest slots; at 96 keys
93–97 KB. Nginx's 500 paths need 378 KB; full curl and CMake remain dense.
The scalar lower bound is 15 KB at 96 keys and 156 KB for nginx, excluding
map/entry overhead. Returning a whole bank can be one lookup rather than
up to 16, so measure construction **and** updates/response generation
before choosing a more complicated tree.

Run `python3 projection-occupancy.py <cmake.tar.gz> <curl.tar.gz> <nginx.tar.gz>`.
This measures digest slots only, not heap allocation, lock duration,
peak memory, speed, or throughput. MA2666 is the native root and branch
compatibility check; no protocol change is proposed.
