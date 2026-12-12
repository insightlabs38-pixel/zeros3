# MA2388: real sealed packs before promoting the compact DF85 merge sorter

Use real live small packs built with the segment writer, then compare each ordered candidate and optional merge weight on normal timestamps and deliberately tied versions. Both A/A stock arms and compact-sorting A/B share the same verified pack usage. Final physical merge applies both variants to timestamp-preserving copies of the same store, requiring the exact same surviving/created pack IDs and exact object bytes. Timing is scoped to selection unless stated otherwise. Pending.

## Result

Physically sealed 64- and 512-pack stores preserved the exact ordered merge plans in every arm. Compact sorting used about 5% less allocated space in all four selector lanes. Tied timestamps: 15–20% less selector CPU at 64 packs, 29–32% at 512. Ordinary timestamps were near stock split, especially the 512-pack lane. Applied A/B maintenance on identical timestamp-preserving copies produced the exact same resulting pack IDs and surviving bytes. This establishes a targeted selector gain, not a 32% end-to-end maintenance improvement. MA2391 stages the clean compact-only variant.
