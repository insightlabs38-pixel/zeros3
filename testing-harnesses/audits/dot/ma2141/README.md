# MA2141: Compaction source backing (small-group experiment)

Clone the same closed mixed scratch fixture, and compare unmodified victim reads, bounded exact-size reads, and reusable bounded backing with copies of only the winning frames. The normal compaction and its CRC/scan, exact membership, copied frame count, tomb outcome, live bytes, and ten post-reopen objects agree across all 21 runs.

Exact-size alone trims 4.0% of compaction allocated bytes, but paired wall is 1.071× (only two wins). Scratch similarly trims 3.8% of allocation and reduces retained frame-array backing from 212,992 to 145,024 bytes before append, but uses another 71,662 bytes of scratch and wall is 1.205× (zero wins). The retained-frame figure excludes scratch and allocator size classes; it is not an RSS measurement. Do not select either variant on this fixture. A separate larger-group holdout tests reusing the scan-entry slice and a hard buffer bound that covers ordinary rollover groups.
