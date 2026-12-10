# MA1108: verified typed SST memo in actual signed ranges

Fixed 8 MiB serving cache across fresh checked single parse, typed memo, and typed memo plus dense offset/record prefixes. Exact signed output on both 8,192-block wide roots and the narrow actual LZ4HC table; 864 signed reads per normal/race lane and independent Verify.

- One wide object: 35/36 memo hits, typed charge 1.59 MB. Typed-only spared ~75% of allocated bytes in all three pairs. CPU favored memo but magnitude varied.
- Three-object trace: 33/36 hits, typed charge 3.20 MB / total 4.89 MB. Typed-only CPU ratios 0.58, 0.66, 0.73; allocation ratios 0.36, 0.36, 0.35 across the paired controls.
- Dense vectors added 131 KB per wide root, bought a few percentage points of additional allocation reduction, and had uncertain total CPU (one extreme noisy round). Do not retain dense vectors by default. The signed results isolate SST range serving and do not imply changes to whole replay, persistence or codecs.
