# MA1492: slice-based remote-index LRU is locality sensitive

Test a same-key tail shortcut, and scan backwards from the most recently used key instead of forwards from the oldest. Both kept the exact same resident order and victims in 98,304 operations across 32/256/4,096 entries. The timing test isolates key/order maintenance, not current readIndex hash calls, lock contention, or S3 reads.

At 4,096 residents, the tail shortcut dropped repeat-trace medians from 15.85 to 1.10 microseconds, but mixed lookups stayed about 15.5 microseconds. Reverse seek brought mixed down to 0.63 microseconds, yet made the rotation control 19.61 vs 1.23 microseconds. No standalone default. [MA1495](../MA1495/RESULT.md) tests exact constant-time recency instead of choosing a scan direction.
