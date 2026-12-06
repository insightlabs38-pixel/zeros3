# Reproduce MA230

Base engine MA229 SHA-256
`174668e88d9638b893886ef5ab714ee67d204c279d5d0c57a273498ea493cadf`.
Use Go 1.27, GOMAXPROCS=2, GOGC=73, two pinned CPUs and ext4 TMPDIR.
Generate authorization-scoped read-only Git tree listings as in
[MA228](../MA228/REPRODUCE.md). No blob payloads are needed.

From the exact base with the code/ma230_legacy_read_test.go.txt file
copied to ma230_legacy_read_test.go, build the separate reader:
```sh
go test -c -o "$scratch/legacy.test" zeros3.go ma230_legacy_read_test.go
```
In a separate source copy, apply
[7k-page-cut-preview.patch](patches/7k-page-cut-preview.patch) with
zero fuzz. Add the data and main rollout test files. Run:
```sh
MA230_GIT_TREES="$tree_dir" go test -v -count=1 -run '^TestMA230NativePageRollout$' \
  zeros3.go ma230_data_test.go ma230_rollout_test.go
MA230_GIT_TREES="$tree_dir" MA230_OLD_READER="$scratch/legacy.test" \
  go test -race -v -count=1 -run '^TestMA230NativePageRollout$' \
  zeros3.go ma230_data_test.go ma230_rollout_test.go
```
Modes: 0 stock, 1 all 7 KiB, 2 retain older half stock, 3 publish all
under stock then re-emit existing descriptors under 7 KiB (scratch
only). GC only after the report records coexistence. Reader checks
ID, count and full portable SHA. No root patch selected.
