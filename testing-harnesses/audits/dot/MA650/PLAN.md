# MA650: first writable page after cache restart

DF55 verifies whole remote objects independently, and the verified stream may now populate the disk cache. Stock startup reads the physical census but does not populate the per-file map. On the first near-limit put, evictTo targets 90% occupancy. When there is no eligible tracked victim, it reads and sorts the full directory once **per** old victim under the cache mutex. With 4,096 one-page files and 410 removals, the expected visits are about 1.6 million, not 4,096.

Test one sorted snapshot/cursor per eviction invocation; keep the current tracked-victim policy, lexicographic order, writes and range/payload verification. Do not debit credit or count an eviction if unlink failed. Exact A/A and candidate runs with native cache files, independent st_blocks census, survivor/removal verification and CRC-checked reads. Record the remaining tracked-file-map scan cost separately; no new long-lived state or file format.
