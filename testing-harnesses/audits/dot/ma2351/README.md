# MA2351: offload cohort holdout with actual multi-pack groups

Pinned DF82/83. This test replaces the MA2349 all-singleton setup: small pack targets create 216/160 cold packs for independent/shared bodies. The stock plan actually makes 72 bundles in both broad lanes; selecting 24 packs yields two bundles. Both optimized modes preserve every ordered member, cohort, group boundary and dry-run report, including sparse IDs. The independent root-set check spans empty, singleton, two-root, 64-root and shared 65-plus cases.

| Fixture | Cold / selected / bundles | Lazy + inline CPU vs stock A/A | With preselected IDs CPU vs stock A/A | With preselected IDs allocated bytes |
|---|---|---|---|---|
| Broad | 216 / 216 / 72 | .989 / 1.035 | .981 / .990 | .971 / .971 |
| Shared data | 160 / 160 / 72 | .949 / .977 | .943 / .981 | .977 / .977 |
| Sparse IDs | 216 / 24 / 2 | .912 / .920 | .892 / .906 | .930 / .929 |

Seven interleaved repetitions, four dry runs per arm, stats by paired median. Allocation counts fall about 13–15% across broad lanes and 12% in sparse IDs with the prefilter. Broad CPU improvements are small relative to stock split. No transfer/storage difference or applied speedup is claimed; test composition with the binary liveness work before selecting a standalone patch. Reproduce with `bash ma2351/run.sh` then `python3 ma2351/analyze.py ma2351/raw/native.log`.
