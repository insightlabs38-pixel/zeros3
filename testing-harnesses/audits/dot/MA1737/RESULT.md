# MA1737 | Constant-time touches in the existing remote read-index LRU

Independent patch for DF77/78 6f3505b4ce112793e6ea6245bd2485b0f8933416. Apply the complete patch with patch --fuzz=0 -p1; it includes the test-only fixture reset adaptation. One keyed standard-list node per admitted index replaces a scan and move in the key slice. Duplicate insert, charge, oldest eviction and one-oversize exception behave as before. No new policy or encoded/index format.

[MA1735](../MA1735/) compared identical eviction sequences and found 65,536 lookups 3.07→1.96 ms at 64 entries, 12.16→2.34 ms at 512, and 89.42→3.39 ms at 4,096. Those are cache operations, not end-to-end reads. This patch checks actual oldest eviction after touching a cached local stub index and passes healthy native remote signed span, cold codec and offload/read/recall/collect controls. Five focused checks, four race checks, Linux amd64/arm64 and exact patch application; unchanged producer checksum table.
