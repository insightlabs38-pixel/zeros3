# MA1911: Combine streamed tombstone reads and bounded durable writes

DF79, no disk format change. One independently reproducible source
patch combines MA1905's exact historical streaming reader and MA1906's
bounded writer for files larger than 16 KiB. Length checks, SHA-256
and ID order remain required. Read scratch uses 16 KiB plus the typed
result; write scratch is bounded at 16 KiB. Staging durability and
generation visibility order remain unchanged.

Seven focused and six matching race tests pass, including native
refresh, snapshot retention/reactivation, compaction and generation
publication recovery. Both Linux targets built; source provenance,
exact zero-fuzz reconstruction and unchanged producer sums are in
the adjacent receipt. This is not a full repository suite.

Use [the similarity portfolio](../DF79-SIMILARITY-PORTFOLIO.md) and
its `tombstone-io` mode to reproduce without modifying a checkout.
Do not stack the individual read or write patch on top of this one.
