# DF49 Parquet audit decisions
- **Selected:** [MA466](MA466/SELECTED.md) is exact first-occurrence index reuse for inferred dictionaries, not for explicit dictionaries. It saves ~18–20% of whole-replay allocation in the two dictionary-heavy native fixtures. See [held-out entire replay](MA466/HOLDOUT.md), not just the isolated table build.
- **Narrow candidates:** [MA465](MA465/RAW_ONLY.md) raw-page assembly and [MA470](MA470/README.md) bounded compressed V1 buffer have exact native evidence, but timing is still inconclusive. The larger V2 fusion is not selected.
- **Not selected:** [MA467](MA467/WIDE_ONLY.md) guarded leaf unpack causes lower-width regressions even where isolated large widths win. [Run-level gating](MA473/PLAN.md) and [width census](MA467/ma467_width_census_test.go) address actual workloads.
- **Wide target:** [MA468](MA468/README.md) found canonical metadata dominates a synthetic 1,024-column short range. [MA471](MA471/PLAN.md) is testing genuinely owned retained state; the original already-parsed measurement is not a cache result.
- **Compatibility:** [LR245](LR245/README.md) preserves exact ALP bytes opaquely. The [native archive optimizer](LR245/OPTIMIZER.md) kept the official ALP and ordinary BSS samples in CDC.

See [mapped coverage](indexes/DF49_PARQUET_COVERAGE.tsv) and [exact audit overlay order](RECENT_DF49.md).
