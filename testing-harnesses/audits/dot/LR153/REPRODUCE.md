# Reproduce LR153

Go 1.27; selected MA237 source SHA-256 `2130a8ab09f4b488e818475c1993d1d8b60d924be7630d78bbe0393c290301c5`. Recreate Git tree fixtures through [MA228](../MA228/REPRODUCE.md). Rename test copies from .go.txt.
```sh
LR153_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestLR153NativePlacementTrace$' zeros3.go lr153_data_test.go lr153_native_trace_test.go > native.log
python3 code/replay.py lr148-trace.log native.log > placements.csv
```
The input lr148-trace.log is the original native trace.log in the [LR148](../LR148/README.md) evidence. The two holdouts check every native decoded row, not just SHA. The output can be compared byte for byte to placements.csv in the archive (SHA256SUMS verifies parts). `code/frozen.md` is the original acceptance gate.
