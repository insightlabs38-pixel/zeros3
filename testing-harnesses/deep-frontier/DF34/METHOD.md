# DF34 method

## Question
Where does the optimizer's choice lose bytes or read time once compression, dependencies, retention and physical
placement interact, and which correction is worth its cost in the native engine?

## Workloads (public registries, every wire file checked against its published digest)
- Dev (screening): F18's three splits, refetched with F18's `fetch_f18.py` (pinned at audit ref `4e8644d3`): `dev`
  (ts-js, esb-elf, mime-json, npmA, tgz, rnd, small; 154.8 MB), `holdout` (vue-js, rdom-js, lcss-node, bcd-json,
  npmC, tgz, controls) and `holdout2` (three-js, lodash-js, rollup-node, chart-js, tsdom-dts). F18 has already
  inspected all three, so they are dev data here.
- Fresh holdout `df34` (`code/fetch_df34.py`, rules in `FROZEN.md` committed before the fetch): ech-js, bab-js,
  tw-node (Rust native module), emoji-json, npmE collection, tgz, rnd/small controls; 114.4 MB, 1,978 objects.
  No version or member was missing (no deviation).
Every store is ingested once through the engine's PutObject path (F18's `TestF18Ingest`, versions in version order).

## Lanes (code/lanes.sh, code/holdout34.sh; strictly sequential on one idle 4 vCPU host)
F18's maintained chain, each step a separate CLI process (`code/engine_lane34.py`): `authority optimize -apply`
(CLI defaults: global search, region discovery, mixed profile), gc, repack -recompress, compact, gc,
`verify -deep`; then every current and retained version is read back and compared with its manifest SHA-256
(F18's `TestF18Read`). `DF34_COLD=1` appends `tier init cold`, current+history -> cold, `tier rebalance -apply`,
gc, `verify -deep` and the read-back. Allocation is st_blocks of the store without plan and remote caches.
`cdc` = the same chain without optimize. Engines: `base` = DF33 close (9fc3850), `n9`/`df34` = DF34 discovery.

## Attribution (Phase A, code/attrib.py)
Planned saving = model bytes of the all-CDC selection minus the plan's (`cdc_only.bytes - planned.bytes`, records
priced by packPriceLen = DEFLATE-6 or raw). Realized saving = final allocation of the cdc lane minus the optimized
lane's, hot (after repack) and cold (after rebalance to LZRC packs with DF33 dictionaries).

## Exact-small reference (code/zeros3_df34_oracle_test.go, tag df34bench)
Builds the planning graph the CLI would (defaults, plan only), runs the global search, then for every movable
partition enumerates every allowed option combination (same allowed set, depth, base and read-gate feasibility,
same objective) when the product of option counts is <= 65,536 (the planner's own exhaustive pass stops at 1,024
with read pricing). Exact in the modeled objective only, not in physical bytes. A limit of 2^22 did not finish the
dev graph in 6 CPU-minutes and was abandoned.
