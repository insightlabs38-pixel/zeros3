# DF63 Git packed-object review
- [MA829 single qualified patch](MA829/RESULT.md): reuse the DEFLATE decoder already owned by each private reader and reset it for each stream. Application and authority not changed. [MA826](MA826/RESULT.md) separates its large native cost reduction from the minor scratch-buffer effects and short fixture controls.
- [MA820](MA820/RESULT.md) holds child-list borrowing and retired-frame clearing as possible further work: tested roots, sample outputs and CRC/identity receipts, no material aggregate allocation result.
- [MA830](MA830/PLAN.md) collects post-inflater parse/resolve profiles rather than assuming the old hot-path ordering. [LR380](LR380/PLAN.md) records the storage literature and pinned Git pack fixture process.
- Exact DF63 source stamp included. Recompute the one stamp and verify per-kind producer fingerprints when composing with [the independent Zstd portfolio](DF63-ZSTD-READ-REVIEW.md). Audit branch only.
