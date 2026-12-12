# MA2374: pipelined range prefetch should match the units it actually reads

The pipelined reader plans and decodes complete verified records, then slices its boundary chunks for the HTTP response. The shared serial prefetch planner still asks for partial restartable spans at its range boundaries. This probe changes only the pipelined caller to prefetch full record extents, holding the MA2370 branch-order change constant. Compare large unaligned signed ranges, aligned whole pipelined controls, the same large range with one worker (serial), and 4 KiB serial. Count true pipeline starts, actual prefetch boundary lookups, backend bytes and GETs. No inference from range length without observed path activation; no patch selected before repeatable results.

## Result

All 96 signed replies were exact, with observed serial/pipelined branches as requested. For the unaligned pipelined 5 MiB Zstandard-source case only, both stock arms used 3 backend GETs in every repetition and the candidate used 2, with exactly the same 1,425,408 backend bytes. The nginx fixture used 2 in all arms. Whole and serial controls retained the same planned partial lookup counts and backend byte/request totals. No reliable wall speedup over both stock arms. MA2378 tests early and late normal client cancellation before accepting a clean port. This is not a change to proof or to the actual verified record read.
