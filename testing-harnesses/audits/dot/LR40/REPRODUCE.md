# LR40 reproduction

Use Linux amd64, Go 1.27.0, Python 3 and a scratch checkout with DF39 a87a40f288f58495b4ec8049522ff31cd2fb4d43. Regenerate the wider text/ladder (LR37) and group-true (LR34) fixtures with those units' published recipes; use their fixture parent directories below. Do not point these tests at a user store. Optional vendor-specific flash instructions are not used. Sparse tests use only generated copies and explicitly require 4 KiB host blocks.

```bash
bash code/reproduce.sh smoke "$REPO"
LR40_TEXT_ROOT=/tmp/LR37/native-fixtures LR40_GROUP_ROOT=/tmp/LR34/wide_fixture \
  bash code/reproduce.sh capture "$REPO"
bash code/reproduce.sh packs "$REPO"
bash code/reproduce.sh timing "$REPO"
LR40_TEXT_ROOT=/tmp/LR37/native-fixtures bash code/reproduce.sh bridge "$REPO"
bash code/reproduce.sh qualify "$REPO"
```

The capture and bridge patches are lab instrumentation, not engine features. The standard library pack/clean source is independently usable with fixture frames. Original cache frames and high-volume keyed traces are not checked in; their content hashes and aggregate rows are provided. Recompiled engine binaries can legitimately choose different cache keys because the executable fingerprint is part of the native contract. Edit CPU_1/CPU_2 if needed, keep order reversal, and do not equate allocated-block changes to flash write amplification. Tests check planner selections and file bytes; no production cache migration or crash-durable group compaction is supported.
