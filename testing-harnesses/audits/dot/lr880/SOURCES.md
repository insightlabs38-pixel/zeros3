# LR880 primary literature

- [HMFS, SoCC 2025, §§2.3, 3.5–3.6](https://raw.githubusercontent.com/kurodes/SoCC25-HMFS/main/Accelerating_Distributed_Filesystem_Metadata_Service_via_Decoupling_Directory_Semantics_from_Metadata_Indexing.pdf): separates name lookups from ordered directory reconstruction; its explicit links and distributed locking do not transfer directly to S3's flat key/prefix/ID order.
- [Cheetah, EuroSys 2025, §§2.3, 3.1–3.2](https://home.cse.ust.hk/~kaichen/papers/cheetah-eurosys25.pdf): aggregates metadata so it can be updated atomically, while payload durability is separate. That favors leaving ZeroS3's journal and authoritative map unchanged; an optional range view should not add a second durable authority.
- [RASK, FAST 2026](https://www.usenix.org/system/files/fast26-zhao.pdf): bounded log structure in range-index leaves amortizes overlapping changes but introduces cleanup and fragmentation tradeoffs. The useful analogue is a small roster edit overlay, not a block interval index.
- [Tiered-Indexing, VLDB Journal 2025, §§2, 4–5](https://link.springer.com/article/10.1007/s00778-025-00928-6): preserving efficient range traversal requires treating a sorted resident view differently from a general hotspot cache. Compare targeted churn and burst churn, and price read and update work separately.

This study uses real sorted path distributions, not reported timing from
any of these papers. Open content was used directly. No new persistent
layout, distributed-failure model, or default change is implied.
