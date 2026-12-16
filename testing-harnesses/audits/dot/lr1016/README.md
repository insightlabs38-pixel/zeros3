# LR1016: mixed footer widths are not a universal compromise

Use the measured footer lengths from MA4202/4204, but no inferred workload.
After the inline trailer, price exact body overlaps with 4/16/32/64 KiB
suffixes, early metadata, boundary and whole-footer requests in three
explicit synthetic mixes. Report logical bytes, opened frames and a
hypothetical weighted price (0/4,096/16,384 byte-equivalents per frame,
plus 96 per stored descriptor). No compression, cache, packing, time
or source-service inference. The adaptive solution is exact only over
the stated candidate boundary mesh and maximum of twelve external parts.

At the illustrative 4,096 setting on both actual large-footer geometries,
the 16/48 ladder raises price roughly 9–10% over End-16 in the small mix
and 4–5% in the mixed case. It helps the full-driven mix by 7–9% over
End-16, but a different width is near its result. The guarded adaptive
partition beats End-16 by ~10–11% on the small mix, ~5–6% on the mixed,
and ~8–10% on the full-driven mix. Each label optimizes a known synthetic
mix; portable selection is unproved. Raising the per-frame penalty makes
unsplit optimal in the smaller full-driven panels. No default or
mixed-ladder implementation until genuine request traces justify it.

[Apache's open modular-footer draft](https://github.com/apache/parquet-format/pull/623)
separates selective metadata streams at the format layer. [Oasis §5.2.1](https://www.vldb.org/pvldb/vol20/p941-dann.pdf)
loads the ordinary footer before projecting data. Both motivate the
separate LR1012 DuckDB trace, not borrowing any published speedups.
Reproduce: `node lr1016/screen.js >lr1016/model.json`.
