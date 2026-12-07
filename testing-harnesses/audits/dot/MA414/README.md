# MA414: stream stored ZIP members while building the canonical body

**Selected in the closed-DF48 audit overlay.**
Keep DEFLATE analysis in current bounded worker batches, but copy a stored member to the output-ordered canonical body in chunks instead of keeping its full plaintext buffer. One shared 1 MiB scratch maximum; all bytes still feed the same durable file path and complete reconstruction proof. Failure reading the required stored member aborts the canonical build.

| Native archive shape | Encode allocation old → streaming | Median build time |
|---|---:|---:|
| One 22 MiB stored entry | 24.72 → 2.70 MB | 23.15 → 21.41 ms |
| Several stored entries, 22 MiB aggregate | 24.72 → 2.70 MB | 29.03 → 21.51 ms |
| Stored plus DEFLATE | 34.68 → 12.66 MB | 116.52 → 113.81 ms |

Exact recipe digest and canonical stream digest match the original for every arm. Every full archive reconstructed to the expected SHA-256, and normal ZIP boundary, cross-format, producer-identity, race and standalone gates are recorded here. Allocations are cumulative around native encode (not process RSS); timing is on this cloud host with the inputs resident in memory. No format changes, no remote performance claim. Reconstruct after MA410 then MA413 then MA414; copy tests to the native root before reproducing.
