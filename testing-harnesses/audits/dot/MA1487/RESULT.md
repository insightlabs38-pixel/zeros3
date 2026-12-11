# MA1487: qualify the allocation-free dictionary hit patch

Standalone patch against DF71/72 engine blob `6eacd949501922ae8a80a1a84cfdabaf6434440a`. The diagnostic now passes a six-byte digest prefix by value instead of slicing the whole digest parameter, so the successful lookup no longer pays for a heap copy. Hex output and error wrapping stay intact. No policies, locks, limits, pack bytes, or verification steps changed. The generated whole-source seal changed; the producer key table was byte-identical.

[MA1485](../MA1485/RESULT.md) measured 32 B and one allocation removed per hit in every warm benchmark cell, with no claim about signed throughput. The final source passed all five selected lanes normally and under the race detector, including 100 concurrent signed reads in each mode, 256 diagnostic prefix controls, a native cold round trip with deep verification and reopen, and prepared-preset checks. Both Linux builds passed. The patch applied with zero fuzz to the pinned engine and reproduced the exact tested source.

Apply [dictionary-hit-allocation-df7172.patch](dictionary-hit-allocation-df7172.patch) to the pinned source. The accompanying signed test and receipts are independent of the experimental RWMutex and cache-policy prototypes.
