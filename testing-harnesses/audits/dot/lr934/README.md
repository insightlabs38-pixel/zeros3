# LR934: exact ZIP restart spacing is cheap at the dense end

Two public PyPI wheels with exact digests: Pydantic Core
2.50.2 (compiled extension) and SQLGlot 28.0.0 (Python).
Replayed native DF107 ZIP representations. The selected
entries had 202 and 17 actual restart units. All timed
outputs matched original compressed bytes, in five ordinary
interleavings and one separate raced correctness round.

Full index versus hypothetical every fourth re-delta-coded:
611 → 158 bytes for Pydantic Core; 164 → 54 for SQLGlot;
563 bytes total, about 0.020% of the two archives. That's
encoded index payload accounting, not a physical store
measurement. Actual tested recipes and pack bytes were left
unchanged; only restart selection was throttled.

| Scatter, 24 × 4 KiB | two stock medians | stride 2 | stride 4 | stride 8 |
|---|---:|---:|---:|---:|
| Pydantic Core | 294–301 ms | 361 ms | 448 ms | 588 ms |
| SQLGlot | 115–118 ms | 123 ms | 164 ms | 235 ms |

Stride four regenerated 763 KB instead of 295 KB on
Pydantic Core and 347 KB instead of 198 KB on SQLGlot.
The byte-aligned exact-start arm didn't help random scatter.
It avoided nine decoded units in Pydantic's aligned-neighbor
trace and one in SQLGlot's three-query aligned trace.
Keep dense as the default. Treat exact-start as a narrow
follow-up only; require legacy/whole verification coverage.

[Granularity preprint](https://arxiv.org/html/2609.16731v1),
[authenticated restart study](https://doi.org/10.3390/rs18244311),
and [Rapidgzip](https://arxiv.org/html/2308.08955) motivated
the dimensions. None purports to predict these ZIP ratios.
