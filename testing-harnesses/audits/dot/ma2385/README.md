# MA2385: clean bounded prefetch for actual remote bundle members

On integrated DF84/85 plus MA2377, prefetch a combined set of ranges only where verified members share the immutable object SHA, size, key and store root. Keep standalone objects on the original path without grouping allocations. Keep the total rounded envelope below a quarter of the existing cache cap; under pressure the original per-pack dispatch remains. Data/cache verification is unchanged.

MA2375 direct native tests showed matching bytes with 2 GETs to 1. MA2379 found 5 or 6 to 1 on authentic signed whole reads with no byte increase, and no regression in one-member controls. Focus, race, precise replay of the patch and Linux builds still have to qualify the clean ports. It is separate from MA2384 pipelined edge handling; do not add the GET reductions.
