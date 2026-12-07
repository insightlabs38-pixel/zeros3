# MA327: Reuse the just-computed local chunk SHA for signing

**Selected for local per-chunk uploads only.** After reading a source
range, the existing worker hashes the exact copied bytes and compares
with the scan digest. Reuse that computed binary SHA-256 to sign the
same bytes instead of hashing the payload twice. All other callers
still hash their bodies in the normal path; bulk frame, relay and
response verification/limits are unchanged.

| Signed v1-stage bytes | CPU candidate / stock | CPU A/A | Wall candidate / stock | Wall A/A |
|---|---:|---:|---:|---:|
| 256 KiB | .834 | .932 | .874 | .916 |
| 4 MiB | .901 | .985 | .973 | 1.016 |
| 12 MiB | .877 | 1.084 | .892 | .933 |

45 signed loopback upload comparisons, five rotations with two stock
arms. Readback verifies every expected digest and exact chunk content.
Both signer variants send the same payload hash for the same request
bytes. This selects a localized CPU improvement, not a new sync
protocol or a total transfer-speed guarantee. Allocation is near neutral.

Normal and race authentication/body-header checks, signed source-offset
uploads and existing bulk/v1 parity, replication and mutation-abort tests
pass. The selected result consolidates the two implementations into the
shared bounded-response path; its generic nil route is unchanged.
