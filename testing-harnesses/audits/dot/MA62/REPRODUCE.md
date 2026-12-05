# MA62 reproduction

Run on Linux amd64 with Go 1.27.0 and Python 3 in a fresh scratch copy of this unit. Use a checkout containing closed DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43 and MA61 close e4ca2d1fb6aa738665cce35c9b61b4bdd80b26c1. All artifacts refer to that pin; do not apply experiments to an actual store.

```bash
bash code/reproduce.sh model "$REPO"
bash code/reproduce.sh benchmark "$REPO"
bash code/reproduce.sh native "$REPO"
bash code/reproduce.sh qualify "$REPO"
# To replay wider native cases, point at fixture parents from the published
# LR34 and LR37 REPRODUCE.md, not a real authority store:
MA62_TEXT_ROOT=/path/to/LR37/tmp/native-fixtures \
MA62_GROUP_ROOT=/path/to/LR34/wide_fixture \
    bash code/reproduce.sh native "$REPO"
```

Stock is required to fail the explicit reporting regression; an unrelated failure is not counted. The patched/native authoritative receipt includes 20 applied records, whole and ranged bytes, verification and reopening. Benchmark output records individual repetitions as well as matched summaries. Change CPU_1 and CPU_2 if unavailable, but do not change CPU between members of the same pair. Scope-lazy and report-pins comprise the core engine candidate; scope-oracle-composed layers the MA61 oracle-storage patch only as an exact dependency experiment. The other prototypes remain separate. No change to records, formats, disk quota, or default planner policy.
