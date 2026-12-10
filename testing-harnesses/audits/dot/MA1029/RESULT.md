# MA1029: guard or tighten deep splice read-ahead

Decision: keep the existing reader. No production patch. Pin: integrated DF65/66 097a411a83bf7e7a323ddc16d3c9f05e929b0b40.

- Exercised independently: single-eligible-segment bypass, deadline at last touched plain byte, 64 instead of 128 KiB cap, combined changes, and unchanged A/A. Used reopened native packed stores, nested TAR with jq archive and ZIP children versus a 48-child TAR, warm and re-opened cases, and 100 B/4 KiB/64 KiB widths.
- All 1,296 timed signed range bodies, 108 warm primes, and 12 full responses verified against inputs.
- 33 of 36 fixture/cache/width/round blocks had identical pack ReadAt calls and returned bytes across all six arms. The other three were nested warm round zero, where the initial incumbent differed from **every** later arm, including unchanged A/A; e.g. 31,395 vs 7,654 at 100 B. Do not credit the cache/order effect to the changes.
- No variant earns a read-path change: timing and allocation moved in both directions and the unchanged repeat also moved. The counters are native local pack-level operations, not disk or network transfer.
- Reproducer: generator against pinned source plus native test, script environment, raw matrix and summary. Keep nested child isolation and all validation unchanged.
