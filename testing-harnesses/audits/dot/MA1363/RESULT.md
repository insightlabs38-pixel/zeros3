# MA1363: borrow a bounded buffer for verified raw manifest times

Prototype only. For hot raw binary records up to 4 KiB, read into
a request-owned scratch buffer, check the pack header and exact
SHA-256 payload, and take only the validated time before reuse.
Other forms and failed probes use the existing verified read.
The tested mode keeps the original per-record handle-release policy.

| 1,000-row page | Original B / wall | Direct with allocated buffer | Direct with reuse |
|---|---:|---:|---:|
| Clustered | 381,464 / 0.879 ms | 141,464 / 0.674 ms | 29,464 / 0.609 ms |
| Interleaved | 385,384 / 1.063 ms | 145,384 / 0.945 ms | 33,384 / 0.712 ms |

All vectors matched; both prototype modes hit their checked
raw path on all rows. The reusable arm improved wall in 7/7 and
6/7 pairs. Most of the allocation reduction includes less work in
the general CAS path, not just raw buffer reuse. This is not a
serving-policy patch: use the engine's shared verifier in the
next implementation and verify compressed/legacy/loose fallback
plus authorized signed LIST on separate store layouts.
