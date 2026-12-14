# LR848 · Interpolation and radix routing over namespace fences

[RocksDB's May 2026 implementation](https://rocksdb.org/blog/2026/05/04/interpolation-search.html)
targets near-uniform index keys. [LiBox (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p836-jiang.pdf)
reduces late search work using exact boxes and vector search. The
[EDBT 2026 LSM benchmark](https://openproceedings.org/2026/conf/edbt/paper-111.pdf)
tests which index granularity earns its memory and [ESA 2026 smoothed
analysis](https://drops.dagstuhl.de/storage/00lipics/lipics-vol388-esa2026/html/LIPIcs.ESA.2026.15/LIPIcs.ESA.2026.15.html)
separates interpolation's distribution assumptions from exact lookup.
These are inspiration for an append-free routing probe, not claims of
reproducing the research systems.

Run `sha256sum -c lr847/archive.sha256` and
`python3 lr848/replay.py`. Use four release trees at one and 12
simulated tenants, modeled DF94 restart spacing and fixed 88-byte rows,
plus two integer controls. All 184,520 decisions matched an independent
predecessor oracle. Exact bounded interpolation reduced uniform probes
12.0→3.0, but never admitted any of the eight archive lanes. One
interpolation pivot plus ordinary binary fallback was worse in every
archive lane. A first-discriminating-byte, 1,028-byte radix window cut
mean comparisons about 0.7 at 2,300 CMake fences; curl's small table
saved ~1.3. No native time, space or physical I/O claim.

Hold a new production index. Compare a more substantial routing
opportunity only where the one-byte partition cuts many actual probes;
MA3076's direct comparator showed that saved comparisons need not
translate to whole-request speed.
