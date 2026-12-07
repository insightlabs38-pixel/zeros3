# DF49 Parquet audit decisions
- **Selected:** [MA466](MA466/SELECTED.md) is exact first-occurrence index reuse for inferred dictionaries, not for explicit dictionaries. It saves ~18–20% of whole-replay allocation in the two dictionary-heavy native fixtures. See [held-out entire replay](MA466/HOLDOUT.md), not just the isolated table build.
- **Selected narrowly:** [MA465 raw-only](MA465/SELECTED.md) cuts ~13–14% of allocated bytes on two uncompressed producer files while preserving exact output. [MA470](MA470/FIXED_CPU.md) and broad V2 fusion stay out after the CPU controls.
- **Not selected:** [MA467](MA467/INLINING.md) and [MA473](MA473/README.md) show why run-level wide-bit optimizations need native qualification, rather than microbenchmarks alone.
- **Wide target:** [MA471](MA471/STORED_AND_COLD.md) verified physical exactness and measured first-miss cost. Full-storage warm evidence is in [MA471](MA471/PHYSICAL_ABBA.md) but admission remains open. [MA474](MA474/SELECTED.md) improves the miss path independently and is selected.
- **Compatibility:** [LR245](LR245/README.md) preserves exact ALP bytes opaquely. The [native archive optimizer](LR245/OPTIMIZER.md) kept the official ALP and ordinary BSS samples in CDC.

See [mapped coverage](indexes/DF49_PARQUET_COVERAGE.tsv) and [exact audit overlay order](RECENT_DF49.md).
