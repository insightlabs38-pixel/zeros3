# LR869 · Equal-byte replacement controls, no policy selection

[SR-Gadgets (September 2026), §§5–6](https://arxiv.org/html/2609.30468v1)
motivates testing warm seeding and repeated scans, not attributing scan
resistance to a single hit bit. [Caching Policies based on Object
Sizes (October 2026), §§2.4 and 4](https://arxiv.org/html/2610.21035v1)
compares request and byte objectives. [S4-FIFO (OSDI 2026)](https://www.usenix.org/conference/osdi26/presentation/xia)
learns heuristic parameters at cache scale, not once per short decoder
request. Here the techniques are simplified comparator policies; no
paper's full system or production result is reproduced.

On the two **already filtered** completed raw-read streams, 8 MiB LRU
would hit 6.01–6.06 MB; SIEVE 8.75–8.82 MB; a warm-seeded hot/probation
split 15.58–15.70 MB. Running-mean size protection did not improve the
SIEVE cases. Equal-cap synthetic controls reverse the story: at 8 MiB,
seeding gained 19–22 MB modeled hits on repeat or hot/scan medians,
but lost 12.82 MB on moving-hot controls, even worse than SIEVE's
9.57 MB loss. The independent LRU totals exactly match MA3176's model.

These 456 cells hold payload memory fixed; no CPU, metadata or real hit
claim. Keep LRU for now. First get native MA3180 measurements; a real
replacement experiment would need complete logical-demand and prefetch
traces, not only completed misses. No store-cache admission change.
