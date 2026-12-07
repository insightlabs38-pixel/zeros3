# LR175: Directory metadata materialization under a strict response contract

**Projected preflight is promising; no default from this unit.** ListObjectsV2
must preserve the entries selected by its namespace view and must still reject
a page when the manifest reader rejects a row. The disk/verifier contract is
unchanged, including the incumbent's verified in-process cache policy.
Question: can the writer materialize fields later without guessing freshness?

[HMFS by Lv et al., SoCC 2025](https://raw.githubusercontent.com/kurodes/SoCC25-HMFS/main/Accelerating_Distributed_Filesystem_Metadata_Service_via_Decoupling_Directory_Semantics_from_Metadata_Indexing.pdf#page=6)
separates lookup indexing from listing and ablates pipelining, parallel
prefetch, caching and output compression. Its POSIX list does not promise
sorted or atomic output, so copying its enumeration semantics is inappropriate.
[Fletch by Liu et al., revised August 2026](https://arxiv.org/pdf/2510.08351v4)
uses explicit path-aware cache admission and coordinated update rules; the
performance result relies on hot metadata and managed freshness, not an
unqualified cache of listing rows. The [NFSv4.2 dirent-metadata working draft](https://datatracker.ietf.org/doc/html/draft-ietf-nfsv4-uncacheable-directories-13)
illustrates why immutable entry membership and mutable file attributes need
separate freshness scopes. This is an Internet-Draft, not a standard.
[zBuffer (PPoPP 2026)](https://ppopp26.sigplan.org/details/PPoPP-2026-papers/16/zBuffer-Zero-Copy-and-Metadata-Free-Serialization-for-Fast-RPC-with-Scatter-Gather-R)
and [JOSer (ASPLOS 2026)](https://doi.org/10.1145/3779212.3790179) were scoped
from publisher records; full PDFs did not open. Neither permits changing S3 XML.

| Design under 390,805 modeled cases | Mismatches |
|---|---:|
| Preflight same verifier, retain stamps in original row order | 0 |
| Read current key at write time instead of using the selected version | 390,652 |
| Commit 200 after first success | 203,196 |
| Withhold response but publish first error by completion order | 151,632 |

Counts enumerate finite schedules and error/value states, not real failure
frequencies. They do not certify backend coherence or an alternative verifier.
MA305's real payloads still pay for cache-purged manifest work, and the native
late-failure control retains 500 before any list body. The next native trial
holds only verified timestamps alongside already-selected rows and defers
formatting, rather than adding a durable timestamp cache or sending early XML.
