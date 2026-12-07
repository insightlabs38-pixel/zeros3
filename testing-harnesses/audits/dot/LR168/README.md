# LR168: share fresh proof work across explicitly verified backups

**PROMISING, no runtime change.** Several explicitly co-admitted backups can share a fresh full-object GET for identical immutable objects. This is not a cache across commands. Group identity includes transport/authorization scope, sealed registry generation, object key, kind, ID, length and expected digest. A successful stream applies only to that exact group, but each root's member tuples are checked separately against the actual trailer. Failed transport and byte observations are not reused.

| 16 object refs per root, 8 simulated backup roots | GETs before → cohort | Verified payload bytes before → cohort |
|---|---:|---:|
| Disjoint (0/16 shared) | 128 → 128 | 5,436,046 → 5,436,046 |
| Same scope, 8/16 shared | 128 → 72 | 4,993,890 → 3,099,228 |
| Same scope, 15/16 shared | 128 → 23 | 4,719,237 → 902,004 |
| 15/16 shared, split between two owners | 128 → 38 | 4,719,237 → 1,447,323 |
| 15/16 shared, split between four generations | 128 → 68 | 4,719,237 → 2,537,961 |

The 27 loopback panels vary cohort width, overlap and namespace. Results include independent member rejection on a shared bundle, and separation across owners, generations, and expected digests. Successful body sizes agree in native client accounting and the local test server. No real provider traffic, disk-artifact processing, billing, or production overlap measurement.

Separately, 1,568 finite histories show why the proposed *current-at-report-time* guarantee needs more than admission-time membership. Admit-only accepted 360 histories whose membership no longer matched. Strict closing revalidation accepted 121 and conservatively refused 48 histories whose desired roots still matched despite a changed view. This is a proposed stronger cohort contract, not a claim about the existing single-backup API. A native candidate must first authenticate every local artifact and root, retain stable scope and generation, and either hold a validated cohort view or revalidate it before reporting success. No cache reuse across commands or fictional proof of future protection.

[Sources](SOURCES.md) · [Reproduction](REPRODUCE.md).
