# MA4038: clean packed temporary sort runs

Pristine DF110/111, one producer stamp. Completed runs keep the
same 30-byte per-record headers and payloads, contiguously in
one temporary file. Readers use exact bounded sections; the
scratch input file is separate and the 512-run limit/heap
ordering/per-cursor buffer are unchanged.

Six ordinary and five race tests passed: stable duplicates,
no-spill, all-zero and wide inputs, short-section refusal and
cleanup, complete managed replay at normal and forced budgets,
and equality of 2,472 canonical Roslyn components. Both Linux
builds and patch inverse verified. [MA4008](../ma4008/RESULTS.md)
measured 56 → 2 input-spool descriptors separately; neither test
establishes a device, RSS, or general latency improvement.
The direct first-spill patch and the index trim remain independent.
