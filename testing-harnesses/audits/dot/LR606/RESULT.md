# LR606: One-epoch expiry hints do not reliably beat a free-space target

[ColdMap (ICS 2026) author artifact](https://github.com/minsky922/ColdMap_CBZC) describes forecasting file invalidation from a metadata-only compaction simulation; [ZARC (DaMoN 2026)](https://www.cs.umb.edu/~tpapon/pdfs/zarc_damon_cr.pdf), §2.2, separates start and stop thresholds and reserves empty zones. [S-RocksDB (PVLDB 2026)](https://www.vldb.org/pvldb/vol19/p3202-shin.pdf), §§4–5, distinguishes adaptive work under headroom from deterministic action near limits. None is a recipe for ZeroS3's reference lifetimes.

A reproducible pack model compares eager cleanup, a nonpredictive resident-byte target, and that same target with a one-epoch forecast as a deferral hint. The hint never authorizes retirement, and is ignored within 24 model units of the ceiling. All arms verify exact surviving identifiers at each epoch, charge old-plus-staged peak and per-tick source/output budgets, and remove wholly dead packs without copy. Ingress is offered rather than rejected when capacity is stressed; a missed resident target is reported, not treated as an admissible store state. The model does not include content reappearance or load traces.

- Across 24 matched scenarios, lookahead staged fewer units than the nonpredictive headroom control in 11, tied 9, and staged more in 4.
- Stable lane at ingress 30 / ceiling 850: 713→665 staged units, same peak and no post-maintenance ceiling misses. The ceiling != peak: model stage reserve is accounted separately.
- Stale-hint lane at ingress 30 / ceiling 1100: 374→382 staged units with no ceiling misses. At 45 / 850, the stable and burst lanes each missed the ceiling once more even though they staged much less over the run. Avoid calling that a win.

No new default, no policy patch, and no native I/O conclusion. The nonpredictive headroom control is the baseline to beat; real reference expiry must include retained history and snapshots. Given these small/mixed gains and actual LR595 pinning, spend native time on measured staging/carry costs first. To reproduce: `python3 model.py > model.csv`.
