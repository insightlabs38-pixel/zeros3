# MA1976: Qualify recurring manifest vectors for copy-heavy snapshots

Do not append the same fully verified chunk vector again when
it exactly matches one of two recent vectors. The object SHA is
only a quick filter; every chunk digest and length must match.
Count all occurrences and retain the original global bound.

Enable sampling only with at least 128 references, and keep it
only after at least two exact hits in the first 32 records.
Each retained vector is capped at 4,096 chunk refs. [MA1974](../MA1974/)
found 59.61→33.74 MB allocation and 94.61→37.90 ms CPU in the
alternating copy phase. [MA1977](../MA1977/) motivated the small
distinct-workload bypass. No wire or checksum change.

Eight focused tests, seven race checks and both Linux builds
passed. The targeted 132-copy alternating fixture verifies
the exact dependency array, occurrence count and final bundle.
Arm64 was cross-compiled; original producer sums stay intact.
