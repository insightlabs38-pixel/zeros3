# MA3198 · Direct packed routing avoids the loose-first regression

A known shadow entry now goes directly to its checked byte range.
Unpacked kinds and route misses still use the ordinary file. All 54
normal and 54 race graphs matched exact graph digests and native hit
counts, with zero warm encodes. Tiny cache bytes stayed 8,192 in
the group versus 200,704 allocated separately. No new mutation,
recency, precedence rule or format is promoted.

| Scope | Direct packed CPU / elapsed | Duplicate loose CPU / elapsed |
|---|---:|---:|
| CMake | 0.999× / 1.003× | 1.203× / 1.259× |
| curl | 1.002× / 1.054× | 1.143× / 1.158× |
| libarchive | 0.916× / 0.939× | 1.015× / 1.018× |

The earlier loose-first CMake and libarchive elapsed losses no
longer recur consistently. Both packed and duplicate-loose timing
vary enough that this establishes exact warm readback, not a
general optimizer speedup. Allocation ratios were about 0.998×.
A broad all-entry read ceiling on the qualified inflater is MA3199;
no packed layout has been deployed.
