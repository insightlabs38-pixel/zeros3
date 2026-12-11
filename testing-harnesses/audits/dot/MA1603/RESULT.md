# MA1603: reuse a private verified source buffer across multipart reads

DF73/74; ordinary, not proof-adopted completion of a 12 MiB object
from a curl release stream. Separate loose and warm-packed sources.
Read and verify each original source chunk exactly as before;
the multipart reader copies its bytes to the CDC reader before
the next source read. One owner reuses encoded/decoded buffers
for packed chunks or exact-size read scratch for loose chunks.
Any other loose size result takes the old full-file path.

| Source | Reads per completion | Median allocated bytes | Paired CPU ratios |
|---|---:|---:|---|
| Loose | 109 -> 109 | 13,183,848 -> 718,872 | .752 / .912 / 1.017 / .937 / .961 |
| Warm packed | 109 -> 109 | 15,940,456 -> 887,960 | .901 / .858 / .832 / .768 / .944 |

Twenty exact assembly hashes and signed ranges across part
boundaries, with unchanged content-defined chunk counts. These
are cumulative allocations, not live or retained heap. Establish
the raw-packed and mixed-storage case before qualification.
