# MA1499: qualify four-byte positions for parsed remote read indexes

Reuse immutable, verified wire headers and payloads instead of building 40-byte decoded rows. Keep one four-byte payload start per entry when the buffer fits in uint32; the int-backed fallback preserves wider geometry. The cache still charges the same serialized wire bytes, so eviction limits and request order do not change in this patch. All bounds, sort, tiling, and index verification checks and the format remain intact.

Production-code microbenchmarks with irregular synthetic offsets and three alternating rounds:
- 65,536 rows: parser allocation **2,621,488→262,240 B**, median parser time 1.31→0.23 ms.
- Same case, uniform warm lookup **175→138 ns** and burst **83→51 ns**. Smaller 64/512/4,096-row controls also improved each paired median.
- Same number of allocations for construction (two); warm lookups stayed allocation-free. Search implementation and row width both change, so this does not isolate their separate CPU effects or imply service throughput.

Six focused tests passed normally and under race detection, including all three native local mock-origin layouts and exact projected entries. A 419-entry equivalence check verifies the int-backed accessor directly; no >4 GiB allocation was required or claimed. Production producer keys remained unchanged, both Linux architectures built, and zero-fuzz apply reproduced the tested files.

[remote-read-index-positions-df7172.patch](remote-read-index-positions-df7172.patch) is standalone for the pinned DF71/72 engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`. The wire-charge model and recency changes are not included.
