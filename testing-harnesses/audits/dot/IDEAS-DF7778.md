# DF77/78 investigation notes

- **I77-01: Skip the unused prefix wait.** MA1639 qualified it; MA1641 carries it with the other multipart improvements.
- **I77-02: Fuse namespace checkpoint reconstruction.** MA1640 held this trial, with little change across one bucket, many buckets and history. Keep the incumbent traversal.
- **I77-03: Plan within the replacement-write budget.** LR540 found only two physical Pareto cases out of twelve on exact matched copies. No default change.
- **I77-04: Page prefix elision.** LR539 modeled 0.44–1.86% on normal release keys, too little to justify another format. Only reconsider for measured large checkpoints dominated by substantially longer, shared deployment prefixes.

- **I77-05: Reduce allocation in validated transaction-unit scans.** MA1644 measured reusable same-key verification and owner comparison scratch; MA1646 qualifies it. Keep full SHA-256 HMAC and exact comparison. MA1643 makes segment record-list growth and full-digest fallback the next local targets.
- **I77-06: Bound the read amplification of coalescing.** MA1648 measured real warm file calls and bytes. MA1654/MA1656 could not make these segment files cold; do not treat advisory hints as device evidence.

- **I77-07: Test erase-free ways to reduce rereads.** MA1659 preserves full verification but raises allocation. Measure compact staging and contiguous journal compare separately before combining further.
- **I77-08: protect demand reads from scan admission.** Separate a cold one-off traversal from a fitting repeated scan and a normal paginated listing. Use exact persisted row digests and bounded-cache controls, not a new storage format.

- **I77-09: Partial pack reclaim.** LR544/LR546 found aligned extents, but actual stock LR547/LR548 is better on raw and already-deflated histories. Revisit only for a credible mixed-liveness compressed cohort with expensive survivor carry. Current pack identity covers all bytes.
- **I77-10: Reduce list-manifest traffic without caching trust.** MA1670 reader windows and MA1672 parallel timestamp extraction were held. MA1674/MA1675 reuse strictly request-local buffers without altering validation. Measure compression-specific scratch and duplicate concurrent work separately before any other production change.

- **I77-11: Reuse per-worker verified manifest scratch in reachability.** A reachability verdict must own all digest/end bytes before another record is read. Prove exact live roots and survivor reads on raw and compressed packs before qualifying. Limit scope to the borrowing stage; do not skip manifest or pack verification.

- **I77-12: Keep explicit release epochs distinct if practical.** LR551 showed class-only gains reverse under retention. LR552's epoch variant saved host pack writes at a pack-count cost; validate overlap and churn in LR553 before any recommendation. This is not a device write amplification claim.

- **I77-13: Stage historical steps without growth.** MA1692 and MA1695 held direct history in normal GC despite byte savings. Keep it out of the qualified MA1697 portfolio. Revisit only if bounded block staging improves whole time without losing exact live roots.
