# Reproduce LR149

Read-only base: MA229 exact source
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Apply page-cuts-lab.patch with zero fuzz only in a scratch checkout.
Use Go 1.27, 2 pinned CPUs, GOMAXPROCS=2, GOGC=73 and ext4 TMPDIR.
Its switch is process-local instrumentation, not a production feature
or a recommendation for the separate metadata archive writer.

Generate the closed DF44/45/46 NUL-delimited Git tree listings using
[MA228's reproducible fixture](../MA228/REPRODUCE.md). Copy the test
from code to `lr149_layout_test.go` and run:
```sh
LR149_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestLR149PageCuts$' \
  zeros3.go lr149_layout_test.go
```
Panel format: mode 0 and 5 are exact stock, modes 1–4 match PLAN.
Rows are independent-checked from native page graph, not the builder's
internal count. The timing receipt also includes file synchronization
and direct measurement overhead; no throughput claim uses it.
