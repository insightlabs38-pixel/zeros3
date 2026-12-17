# Reproduce DF38

Linux amd64, 4 vCPU, Go 1.27.0 (go.mod). Run everything with `env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY`.
`$W` is a scratch directory that other users can read: F8's eacces case needs that.

```sh
# correctness: C3-C9, C11 seeds, online maintenance (also part of the root suite)
go test -count=1 -run 'TestDF38|TestF8|TestF14|TestDF22|TestDF31' .
# C1/C2/C10 with real binaries. F8 harness (unchanged) and the DF37 binary:
git archive origin/audit/df-f7-f14 testing-harnesses/audits/F8/code | tar -x -C $W; F8=$W/testing-harnesses/audits/F8/code
git worktree add --detach $W/df37 c5cf669 && (cd $W/df37 && go build -trimpath -o $W/zeros3-df37 zeros3.go)
go build -trimpath -o $W/zeros3 zeros3.go
for g in 0s 1s; do F8=$F8 ZBIN=$W/zeros3 W=$W/e2-$g GRACE=$g code/e2_managed.sh; done
for m in unmanaged managed-copy; do F8=$F8 ZBIN=$W/zeros3 W=$W/c2-$m MODE=$m code/c2_controls.sh; done
# C10: run the DF37 binary's verify/gc/collect/prune/serve on the C1 store, artifact and restores
#   (raw/c10_old_binary.txt lists the exact commands)
# C11 fuzz, 60 s each
for f in RootManifest Registry Inventory BackupRecord; do
  go test -run '^$' -fuzz "^FuzzDF38$f\$" -fuzztime 60s -parallel 2 .; done
# C12 mutants (about 1-2 min each)
python3 -I code/mutants.py "$PWD" $W/mut
# E1-E4 and E5
ZEROS3_DF38_ECON=1 go test -count=1 -v -run '^TestDF38Economics$' .
ZEROS3_DF38_SCALE=1 go test -count=1 -v -run '^TestDF38MetadataScale$' .
```
Q1 qualification commands and receipts: `raw/qualification.txt`.
