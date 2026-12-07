# Reproduce LR155

Use selected MA237 source SHA-256 `2130a8ab09f4b488e818475c1993d1d8b60d924be7630d78bbe0393c290301c5`, Go 1.27 and two pinned CPUs. Copy source files without .txt and use Git fixture lists from [MA228](../MA228/REPRODUCE.md).
```sh
LR155_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestLR155NativeKeyLanes$' zeros3.go lr153_data_test.go lr154_trace_test.go lr155_key_lanes_test.go
```
Mode 0 is stock, 1 common prefix, 2 delta, 3 short pairs + delta, 4 restart windows, 5 duplicate stock. Collect per-arm medians over nine paired rounds and compare distinct physical and modeled columns. Raw parts contain the initial and stronger wire-checked rerun. No native page writing change.
