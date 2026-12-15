# MA3804: single-piece Git replay allocation win

Stock and three trial arms replayed exact bytes and digest for both
native Git packs and eight historical SHA-1/SHA-256 rows, in ordinary
and race; the existing write/error boundaries passed.

Skip only the redundant concatenation copy when a zlib entry has one
checked component. Median normal allocation: default/REF pack
4,963,400 to 3,341,176 bytes, full pack 14,515,464 to 9,771,336
bytes, about 33% less in all five pairs on each. Header/OFS scratch
saved just 336 and 96 bytes respectively; timing was inconsistent
across both inputs and all arms. No format, disk or elapsed claim.
MA3832 stages only the substantial single-piece change, covering a
legitimate multi-piece fallback and the existing native fixtures.
