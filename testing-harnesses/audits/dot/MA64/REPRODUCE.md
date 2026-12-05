# MA64 reproduction

Use Go 1.27.0, Linux amd64, Python 3, and a checkout containing DF39 `a87a40f288f58495b4ec8049522ff31cd2fb4d43`. Copy this directory to a writable scratch path. No tests should run against a live store.

```bash
bash code/reproduce.sh codec "$REPO"
MA64_FEATS=/tmp/LR40/tmp/native-captures bash code/reproduce.sh captured "$REPO"
MA64_FIXTURES=/tmp/LR37/native-fixtures bash code/reproduce.sh native "$REPO"
MA64_FIXTURES=/tmp/LR37/native-fixtures bash code/reproduce.sh warm "$REPO"
MA64_FEATS=/tmp/LR40/tmp/native-captures bash code/reproduce.sh qualify "$REPO"
```

Regenerate clean text-wide and ladder-wide with [LR37](../LR37/REPRODUCE.md), and the four feature-frame sets with [LR40](../LR40/REPRODUCE.md); do not pass the captures as the native store parent. Native tests copy each store to a per-run temp directory before writing. Override `CPU_1`/`CPU_2` for your host. Keep alternating A/B vs B/A. Linux physical file block counts may differ with the filesystem. The Go source diffs are all against the same unpatched pin; they are neither stacked nor generally composable. No generated cache files or private datasets are required beyond the published recipes.

Individual logs can be restored to a fresh scratch directory with `python3 code/unpack_receipts.py "$SCRATCH" raw/*-receipts.txt`. Recomputed TSVs are compared by `bash code/validate_receipts.sh` after reproducing individual lanes.
