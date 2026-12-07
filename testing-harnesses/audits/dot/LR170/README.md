# LR170: what exact encoder provenance would have to prove

**PROMISING in a trusted fixture; not a production receipt.** MA289 showed byte streams can differ after decoding the same logical record even with the same codec. A candidate witness would need a trustworthy producer, immutable pack body ID, the complete exact encoder build/configuration, and known membership/ordinal of each marked record. The lab uses an authenticated synthetic-writer token and still runs the complete native record/body verification on every attempt. It only avoids recompression where the writer did establish exact provenance.

| 1,024 DEFLATE members | Encoder invocations stock → test receipt | Receipt wall / A/A |
|---|---:|---:|
| All records marked by its author | 1,024 → 0 | .301× / 1.087× |
| Half author-marked | 1,024 → 512 | .633× / .931× |
| Nothing provably marked | 1,024 → 1,024 | .985× / .991× |
| Alternate bytes only in last row, unmarked | 1,024 → 1, still refuses | .307× / .979× |

Wrong profile, wrong scope, wrong pack ID, or invalid receipt MAC all fall back to native recompression. The finite model checks 3,921 histories of marks and bindings: ignoring binding falsely accepts 975 histories; the guarded policy agrees with the exact oracle for all states admitted by the producer-model assumptions. This is not a cryptographic security proof or coverage of real legacy writers.

One pack and profile fingerprint plus a bitset has a 192 B size floor at 1,024 records, before authentication overhead, writer interface, inventory and lifecycle costs. Existing packs do not supply such a trusted identity. Any production design needs explicit writer/reader opt-in scope, authentic atomic receipt lifecycle within the actual sealing transaction, build and option identity (including external compressor/backend behavior), migration/recovery and invalidation tests. No format, runtime or verification default changes published. [Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
