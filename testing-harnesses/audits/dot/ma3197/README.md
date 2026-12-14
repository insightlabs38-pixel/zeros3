# MA3197 · A loose-first tiny-cache fallback is not a speed patch

On three real archive scopes the shadow group served 16 native
shortlist hits per treatment pass. Across 24 normal and 24 race
graphs, graph digests and native hit totals remained identical, with
zero warm re-encodes. The test confirmed the grouped entries never
got written back as loose files. The 49 frames occupy 8,192 ext4
bytes in the group versus 200,704 as loose files.

Warm allocation stayed almost flat. Median elapsed ratios by scope:
curl 0.963×; CMake 1.181×; libarchive 1.128×. Every measured CMake
and libarchive pair was slower in elapsed. This variant attempts
a missing loose open before using the known packed location, so
don't adopt it as the read path. MA3198 separately compares direct
index-first lookup on disjoint keys with duplicate-loose controls.
This experiment is not a mutation, eviction or production format.
