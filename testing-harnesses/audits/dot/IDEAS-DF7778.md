# DF77/78 investigation notes

- **I77-01: Skip the unused prefix wait.** MA1639 qualified it; MA1641 carries it with the other multipart improvements.
- **I77-02: Fuse namespace checkpoint reconstruction.** MA1640 held this trial, with little change across one bucket, many buckets and history. Keep the incumbent traversal.
- **I77-03: Plan within the replacement-write budget.** LR540 found only two physical Pareto cases out of twelve on exact matched copies. No default change.
- **I77-04: Page prefix elision.** LR539 modeled 0.44–1.86% on normal release keys, too little to justify another format. Only reconsider for measured large checkpoints dominated by substantially longer, shared deployment prefixes.

- **I77-05: Reduce allocation in validated transaction-unit scans.** MA1644 measured reusable same-key verification and owner comparison scratch; MA1646 qualifies it. Keep full SHA-256 HMAC and exact comparison. MA1643 makes segment record-list growth and full-digest fallback the next local targets.
- **I77-06: Bound the read amplification of coalescing.** MA1648 measured real warm file calls and bytes. MA1654/MA1656 could not make these segment files cold; do not treat advisory hints as device evidence.

- **I77-07: Test erase-free ways to reduce rereads.** MA1659 preserves full verification but raises allocation. Measure compact staging and contiguous journal compare separately before combining further.
- **I77-08: protect demand reads from scan admission.** Separate a cold one-off traversal from a fitting repeated scan and a normal paginated listing. Use exact persisted row digests and bounded-cache controls, not a new storage format.
