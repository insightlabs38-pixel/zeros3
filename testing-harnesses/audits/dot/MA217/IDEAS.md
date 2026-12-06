# MA217 follow-ups

**DOT-I-MA217-01: Segment reclaim independently of tag geometry.** LR82
found a single active cache file pins old pages since it is ineligible
for eviction while being extended. Separate the victim granule from
MA217's tag packing. Preserve full original object identity and global
page-index CRC (even when physical index is local to the segment). Test
normal verified range GETs first, then hot-scan interference and actual
writes at equal physical budgets. Only combine both layouts after each
isolated behavior has a proved scope. Confidence: native trace exists
and offline model shows large misses/writes tradeoff; integrated result
not known yet.
