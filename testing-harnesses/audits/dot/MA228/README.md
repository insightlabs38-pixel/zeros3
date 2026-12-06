# MA228: A hash-ranked page cache wins some histories but not ZeroS3's

**NEGATIVE_WITH_EVIDENCE for default adoption.** The strongest
[LR148](../LR148/README.md) replay candidate survives an actual
synthetic catalog read yet loses on authentic overlapping Git trees.
Keep stock first-fill, and retain the native preview for later use.

The low-rank variant only changes admission for already verified
snapshots. Its sorted rank array has at most 64 entries per cache,
charged against the existing byte cap. Hits remain map lookups.
Every disk read and full page SHA verification stays. An ordinary
truncated on-disk fixture returned the same catalog corruption
error in all three arms, including after entries had been evicted.
No change to bytes, identities, or coverage.

105 native summary walks across seven generated histories, with
physically identical stock A/A. Hash rank cut rolling heap 13.4%
and mixed-holdout heap 10.5%; shifted holdout improved heap only
0.9%. Interleaved and cold-prefix cases were about 1% worse on heap.

An independent 27-walk normal-GC control uses 5,974 / 6,079 / 6,145
actual paths and blob relationships from the closed DF44/45/46
Git trees. Blob contents are not fetched; surrogate sizes are
derived deterministically from blob identifiers. Hash rank decodes
12,052 rows versus stock 11,167 (+7.9%) and recreates 2.82 versus
2.60 MB of fragments (+8.5%). Total heap grows 7.5% vs +0.1%
stock A/A. Paired wall .991× with A/A .950× does not offset it.

Reproduce the exact preview via [REPRODUCE.md](REPRODUCE.md). No
regression was papered over with a post-hoc size or age gate. The
next independent hypothesis is to reuse first-read raw scratch
without changing admission or removing any verification.
