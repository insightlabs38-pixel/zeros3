# MA507: a full length map serves only a few lookups on 4 KiB reads
720 native scratch-store ranges 1/4/64 KiB across five authentic HAR cases. Every returned byte and all 20,979 declared-size decisions match the existing path. 12,288 lookups miss the recipe's stored-member table; parent/member identity validations are unchanged. Reverse scans alone would visit 3,796,339 slots in this grid.

On the 561-column 4 KiB case, 48 reads make 412 queries, 148 hits and 264 misses, p95 13 lookups. Straight last-match scans need 205,541 visited slots. A one-hash 4,096-bit negative bitmap would safely reject 165 of those misses (62.5%); it still leaves expensive exact scans on all positives and false positives. At 128-column Zstd there are 386 stored/derived table entries and p95 17 queries. 64 KiB reads reach p95 82–139 across the grid, a different density regime.

Test a bounded compact ordinal index rather than concluding that naive scans are cheap. No timing or allocation claim based on this observational census. [MA509](../MA509/PLAN.md) preserves authoritative size and entire digest equality on every successful match. [Raw](raw/census.log).
