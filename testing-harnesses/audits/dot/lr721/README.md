# LR721: compact exact ownership while retaining lifecycle grouping

GogetaFS shows why carrying the same mapping in separate structures can dominate metadata work even when data I/O is efficient. ZeroS3 already uses the authoritative reachability walk to construct a transient per-cold-pack owner set. The smaller transfer is to stop allocating an unused root-name representation before finding any cold references; retain distinct owner identity and the same existing digest.

CloudTS encodes repeated tags as ordinals and chooses compact relation layout. ZeroS3's offload owner set is capped before the "shared" fallback. Start by representing one owner directly instead of allocating a hash set per pack; use the current set and ordering logic once a second owner appears. Whether this actually helps depends on measured singleton rates, not a density assumption borrowed from time-series data.

TapeOBS demonstrates how grouping by observed lifetime can affect reclaim cost. ZeroS3's current cohorts encode reaching roots, not known future lifetimes. Do not change cohort boundaries, rewrite policy, or deletion semantics to imitate tape; LR296's negative grouping evidence remains relevant. The only comparison here is equivalent metadata construction during the same dry-run.

MA2349 controls: sparse/all/shared cold layouts in real temporary stores; two stock labels plus lazy names, inline singleton sets and their combination. Verify pack IDs, ordered bundle boundaries and each cohort digest, then time the same fully checked dry-run. Coverage tests include 0/1/2/64/65/128 owners and duplicates. Sources in `SOURCES.md`.
