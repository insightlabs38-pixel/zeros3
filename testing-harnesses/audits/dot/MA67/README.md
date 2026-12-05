# MA67: Canonical gzip and ZIP reconstruction costs

**Verdict: EFFECTIVE for localized ZIP ranges and reusable gzip plaintext.** On pinned DF39 lines 96,225–97,356, the independent patches preserve exact canonical format, verification and reads. Whole archive streaming is a separate option, not a blanket local-to-remote recommendation.

| Path / generated fixture | Stock | Candidate |
|---|---:|---:|
| 4 KiB inside one large STORED entry, plaintext read | 16,777,216 B | 4,096 B |
| 4 KiB with RAW header overlap, plaintext read | 16,777,216 B | 4,096 B |
| 183,351 B across entries, plaintext read | 33,554,432 B | 182,296 B |
| 384-entry directory, source read | 91,669 B | 65,557 B |
| Warm gzip, five equivalent wrappers and live raw body, temp | 3,276,800 B | 0 |
| Warm gzip, five equivalent wrappers without raw body, temp | 3,276,800 B | 655,360 B |
| Warm gzip, five distinct plaintexts, temp | 3,276,800 B | 3,276,800 B |

- The warm gzip path still inflates and hashes every wrapper and verifies length. It preserves the original graph source only if available under the exact size and plaintext digest. New bodies and the first shared source still spool. Mixed sharing chose the same priced plans, returned five cache hits per run and preserved successful reopen reads; the noncompetitive independent case intentionally chose CDC. No durable-byte savings are attributed to this change.
- The ZIP range path still resolves the declared body and reconstructs every selected DEFLATE stream exactly. Clipping the requested plaintext removes far-forward speculation for STORED, without changing valid bytes. The 3- and 384-entry tail probes avoid a redundant directory read; the 1,280- and 2,400-entry fallbacks were unchanged.
- Direct RAW staging preserved recipe identities; standalone runtime economics were not isolated. Derived-table accounting now charges one shared backing plus actual unit pointer arrays and conservative segment storage. The mixed fixture charge was 9,374→7,191 B; this is cache bookkeeping, not an RSS claim. Keep a wider cache-census gate before broad adoption.

## Residual ZIP DEFLATE allocation
Small ZIP DEFLATE replay was allocating a 4 MiB rounded ring, even when the entire body section was 16 KiB. An independent tested patch caps the requested ring by the concrete SectionReader extent; its whole readable history then fits, while generic readers keep the prior rolling window. The existing gzip stream uses a pipe-backed reader and is unchanged. For a 4 KiB compressed-output range, heap allocation fell from 4,244,712 to 83,176 B per operation in five native file-backed pairs, with the same 16,148 plaintext bytes fetched. Mixed parallel allocation fell from 21.64 to 0.83 MB. This reduces heap work, not the number of DEFLATE units replayed.

## Independent whole-read prototype

The 37.95 MB mixed archive replay used 71.32→37.95 MB logical body bytes and 136.85→27.99 MB heap allocation. Constructor allocation on the two-large-STORED archive was 182.44→35.71 MB including proof, but only 31.79→31.65 MB on the small mixed archive. Five alternating local pairs favored the whole-read prototype; the compile/host load and wide secondary pair ranges rule out a portable speed claim.

Logical body calls grew from 5 to 39 on whole read. Serialized call/transfer math gives a marginal 9.36 ms break-even at 100 MiB/s (without CPU and cache). This is not a measured remote GET threshold. Preserve the bounded build, stream and batch changes separately and leave high-latency/nested backing adoption open. Whole archive and recipe roots remained bit-exact on both constructor sizes.

[Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [ZIP range patch](patches/range.patch) · [Gzip patch](patches/gzip.patch) · [Next](NEXT.md)

### Qualification
Both clean compositions built and passed single-file vet. The full selected ordinary suite passed on both. The bounded variant passed the native MA67, B8 cross-format, ZIP exactness and table tests under race; the small-ring composition passed the separate native and B8 ZIP exactness race run. An extended concurrency/cache race lane was still running at the evidence snapshot; ordinary tests for those lanes already passed. All twelve diffs apply to the pin. Selected authority records match after normalizing per-fixture manifest UUID and generation, and ZIP recipe roots match on both constructor shapes. No full root suite, live deployment or remote-network timing is claimed.

[Method](METHOD.md) · [Reproduce](REPRODUCE.md) · [ZIP range](patches/range.patch) · [ZIP ring](patches/ring.patch) · [Gzip](patches/gzip.patch) · [Next](NEXT.md)
