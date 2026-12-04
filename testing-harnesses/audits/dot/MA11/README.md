# MA11: journal checkpoint hashing, replay and root commits

**ACTIVE.** All source lines 19916–21930 read on Q1 pin 133703d6. Four pinned native candidates and exact diffs: bound small/fully reused checkpoint-prefix hashing, decode a strict archived-time field without quoting again, avoid allocating for no-op prune plans, and reuse the same combined namespace key from root preparation through apply. Existing format, hash, parse, queue and durability gates remain unchanged. [Method](METHOD.md). Exact test and five-pair results pending; keep next step on the branch.
