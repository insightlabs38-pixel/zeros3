# LR873 literature notes

[CloudTS, FAST 2026, §§3 and 4](https://www.usenix.org/system/files/fast26-zhang-kai.pdf)
packs compressed chunks together with explicit lookup boundaries, and
groups by the dimensions that drive reads. That suggests charging for
both block rounding and the index; its cloud access and retention model
does not give us cache-compaction costs.

[RubikFS, FAST 2026, §§4.2 and 6.5–6.6](https://www.usenix.org/system/files/fast26-huang.pdf)
separates grouping/build cost from read efficiency and notes that
an offline builder avoids constraining online workloads. This prototype
intentionally keeps the existing per-entry bytes, with no dedup or
sort-assisted recompression claim.

[GoGetaFS, FAST 2025, §§2–3](https://www.usenix.org/system/files/fast25-pan.pdf)
separates physical deduplication from the cost of its metadata
maintenance. A second mutable index could erase a small-cache win.
ZeroS3's plan cache is disposable, so a later design should first
price bounded immutable refresh or removal, not add a second ledger.
