# MA1348: actual same-tier carry confirms the pruning of copy-biased estimates

This fixture put actual objects, sealed two independent same-tier
overlapping packs, and removed only loose fixture bodies whose
verified packed copy was present. The native dry-run selection
agreed with the stock price. An explicit single-source replacement
then measured deleted and written bytes. Every original object
read back exactly after deep verification and reopen.

| 416,480-byte source | Stock estimate | Primary-aligned | Actual reclaim | Carried bytes |
|---|---:|---:|---:|---:|
| Compressible redundant copies | 121,140 | 83,280 | 83,280 | 333,200 |
| Incompressible control | 83,280 | 83,280 | 83,280 | 333,200 |
| Compressible owned records | 248,270 | 287,010 | 287,160 | 129,320 |

At the 104,120 B threshold, stock selected the first source
and the aligned trial would defer it. Both agreed on the two
controls. This is evidence for actual *same-tier* carry; it
does not assume that a copy in a different tier can replace
a live record in this tier, or that compaction always chooses
only one source. The eligibility rule is still being tested.
