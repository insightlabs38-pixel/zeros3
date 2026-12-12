# MA2385: clean bounded prefetch for actual remote bundle members

On integrated DF84/85 plus MA2377, prefetch a combined set of ranges only where verified members share the immutable object SHA, size, key and store root. Keep standalone objects on the original path without grouping allocations. Keep the total rounded envelope below a quarter of the existing cache cap; under pressure the original per-pack dispatch remains. Data/cache verification is unchanged.

MA2375 direct native tests showed matching bytes with 2 GETs to 1. MA2379 found 5 or 6 to 1 on authentic signed whole reads with no byte increase, and no regression in one-member controls. See the qualification below. It is separate from MA2384 pipelined edge handling; do not add the GET reductions.


## Result

The clean candidate is engine `30d7e699ef2289c27c02faa0fd2afc3208a2d39c` on the integrated DF84/85 pin, including the MA2377 prerequisites. Its patch reapplied exactly. Eight focused checks passed. The clean signed run compared two repeated normal-route runs for each case (a reproducibility check, not new A/B): all 12 responses matched, including member crossing, one-member reads and whole bodies. The direct grouping check also exercised old dispatch under pressure and distinct object keys.

The initial race run exposed that the test restored a global cache cap while its prefetch coordinator could still be using it. The corrected pressure test waits for that work and passed under the race detector; the earlier individual signed/blocked/dictionary race passes are recorded separately, not as a passing initial suite. Linux amd64 and arm64 builds succeeded. MA2392 will independently check the combined patch and corrected tests together.
