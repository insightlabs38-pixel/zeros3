# MA452: defer a refcount-table grow until insertion, not lookup

At exact half occupancy, the previous native table grows before it knows whether a key is new. Checking the old table first did eliminate the unnecessary grow for live and zero-count keys. The test then inserts one new key, verifies the grow still happens, and compares all counts, lengths and memberships. Native whole-mark and builder controls also passed in this same four-arm experiment.

At 65,536 entries, the hit stream spent 1,048,576 B stock versus 0 B with the patch, with similar/slightly worse elapsed time. At 262,144, it spent 4,194,304 B stock versus 0 B; both combined-lane hit streams took about 32.6 ms versus stock's 15.7–18.2 ms. The denser table trades probing cost for memory. Most ordinary builder cells saw nearly identical allocation when this patch was used alone, and it did not add a material native mark saving to MA450 v2.

**Do not select as a default.** The boundary allocation saving is real, but the large hit-only tradeoff is unfavorable, and it does not improve the representative whole mark enough. Keep the patch only as a memory-pressure diagnostic. See MA450 v2 for the separate robust rebuild allocation reduction.

Reproduce on exact raw DF49. Copy this source and MA450's rebuild test, apply neither patch to stock, one at a time for each variant, and both for the last. Set `MA452_CANDIDATE=1` only for the insert-only or combined variant and run the three test names in the evidence.
