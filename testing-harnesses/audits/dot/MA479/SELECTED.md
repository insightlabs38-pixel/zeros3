# MA479: selected bounded Zstd seek hash head and predecessor ring

Selected the two proven allocation changes on the closed DF50 audit source, with no wire change. A bounded seek can reserve a smaller predecessor ring. It may also use a sparse exact-key hash head at sufficiently low occupancy. Dense and ordinary whole constructions keep their established geometry. The sparse hash table can promote to dense without changing match order.

Independent eligible workload measurements reported 33.6–52.5% less allocated volume for [the sparse head](../MA472/ELIGIBLE.md) and 5.3–12.4% for [the bounded ring](../MA475/ALLOCATED.md). They are on distinct panels and are not additive or representative of all reads. Dense allocated bytes across the old matched controls stayed within 0.66%. The combined proof verifies exact stored replay and geometry, not broadly measured speed.

On the exact combined DF50 source, 12 focused tests passed (83.466s): native eligible sparse-head/ring reads, exact chain and wraparound controls, all eight repository Zstd restart fixtures, producer identity, and adjacent native admission/bounds. The eight native dense groups passed separately. Seven targeted race tests passed (26.922s), including both chain oracles and five shorter restart fixtures. The three long restart fixtures ran normally, not under race in this composition. Vet and standalone build passed; the embedded producer-source identity was regenerated on the exact combined bytes.

Selected source SHA-256: 9b347251d1ea277b1550d467ce665f6b9ac52ec7a6ab0e3de49fba6aea02ec47. See raw/forward/ and [the DF50 chain](../reproduce/DF50_CHAIN.tsv). No protected branch writes; no Parquet eager cache or dictionary format changes.
