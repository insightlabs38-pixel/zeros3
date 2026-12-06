# LR147: Keep the complete portable proof, not the payload buffer

**PROMISING.** Paged snapshot publication only stores the SHA-256 of
the hypothetical portable descriptor, but MA178 still retains the
serialized JSON payload just to hash it. MA225 avoided another copy
for paths that need the actual frame, not for digest-only writes.

Four full primary 2026 papers informed the limit: checksum composition
is not a substitute for standard SHA-256, logical equivalence is not
wire identity, and page checks do not replace the full portable proof.
See [SOURCES.md](SOURCES.md). A standard encoder callback hashes the
same header, complete JSON and CRC before the encoder releases its
internal buffer, without retaining a second JSON copy.

140 comparisons, seven rotated four-arm blocks at five row counts:
stock payload+proof, direct proof, duplicate stock, materialize the
exact flat frame then hash it. All agree with an independent full-frame
SHA-256. Force every two-write split of a 12-row JSON document and
check that the legacy proof path gives the same answer; match the
stock timestamp encoding error. The candidate never treats a prefix
as a complete serialized value. SHA, CRC and type semantics unchanged.

| Rows | Stock heap | Direct proof heap | Paired wall | Stock A/A |
|---:|---:|---:|---:|---:|
| 128 | 187,976 B | 155,272 B | .886× | .875× |
| 8,192 | 12.66 MB | 10.59 MB | .894× | 1.125× |
| 65,536 | 98.44 MB | 81.99 MB | .952× | 1.043× |

The large case saves another 16.46 MB of cumulative heap for this
direct proof, not stored bytes. Timing is noisy; no native publish
speed claim yet. Heap pooled by encoding/json still exists.

Follow-up MA227 checks actual cold page writes, warm page reuse and
the expensive counterexample where the page representation is not
eligible and the actual flat descriptor must be published. Decide
whether the extra state is justified only after those cases. The lab
base is MA225; MA226 does not change the proof code.
