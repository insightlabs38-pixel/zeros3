# F57 I1: native archive cartridge cadence
Held as a tested operational tradeoff, not a new format/default. Six real release snapshots (15,15,15,9,9,9 files); all 30 recovery cases verified using only their mounted native archive closures, every file exact. Full native store also deep checked.

| Schedule | Actual bytes written | Cartridges | Maximum restore files | Mean closure bytes | Maximum lag epochs |
|---|---:|---:|---:|---:|---:|
| Full each epoch |585216|6|1|97536|0|
| Differential restart 2 |533504|6|2|142677|0|
| Differential restart 3 |523264|6|3|174336|0|
| Standalone grouped 2 |413696|3|1|137898|1|
| Standalone grouped 3 |340480|2|1|170240|2|

Grouped saves 29.3% or 41.8% of physical archived bytes versus full per epoch, but intentionally delays publication by one or two epochs and raises restore closure bytes. Differential saves 8.8% or 10.6%, without delay, but increases mounted files. Different operational policies are genuinely justified. No arbitrary automatic retention change; not measured on a real tape device or independent physical failure domain. Single tiny history with genuine path revisions; native export times noisy, not generalized. Existing archive format and verification untouched. Future work: holdouts with higher churn and mixed snapshot horizons, declared RPO/mount budgets, and durable scheduled export without altering existing native archive protocol.
