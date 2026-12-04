# LR22: physical storage recovery after exact logical cleanup

Primary tested baseline is DF37 d168103a8cfccac9ca1e5a5ae8bb4426bd7b6356. DF38 at c2b47cab remains active and tests managed remote backup/collect correctness; this project is normal local owned storage only.

LR21 showed that exact resection after pruning can remove 18–40% of representation-reachable bytes, yet it can leave more physical bytes in one fixture. Test why: distinguish dead-packed records, immediately removed chunks, allocator rounding, and building fresh metadata; measure existing repack/segment cleanup after an exact root rewrite versus the same cleanup with no rewrite. Count requested writes and reclaimed bytes independently. No physical or destructive task on a real store. Snapshot/old-version authority, full digest/closure proof and signed exactness must remain.

Start with current original literature on physical/log-structured GC, protected residency, mixed-segment compaction and write-amplification budgets. Use readable complete versions, not abstracts only. Reuse LR21's pinned authentic histories as a bridge rather than as a new held-out family. Preserve actual no-rewrite cost controls, write/byte metrics and failure/negative policies. Do not conflate this local benchmark with remote retention or storage-media behavior.
