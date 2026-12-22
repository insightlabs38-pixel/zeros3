# F49 ideas beyond this assignment (not held work)

1. **Journal compaction for superseded roots.** Every commit leaves a permanent journal frame (~74 B sealed; no truncation exists).
   For keys with high commit rates (appends, counters, manifests rewritten often) frames are 87-94% of settled bytes. A namespace
   checkpoint already proves the visible state; frames older than a durable checkpoint whose roots are superseded and carry no
   history row could be folded away. Changes recovery and audit semantics, so it needs its own design and fence.
2. **Chunk-list pages for object manifests.** A flat manifest is rewritten whole on every change. Immutable pages of chunk refs
   (as multipart parts and F46 volume tables already use) would make an append, a large multipart completion or a volume commit
   O(last page). Measured upper bound for appends here: the 0.7-0.8 KB manifest term per append.
3. **Server-side append retry token.** After a lost reply the client must compare size and tail bytes. A short-lived per-epoch
   table of (token, offset, result), as DF121 keeps for namespace batches, would answer the retry itself.
