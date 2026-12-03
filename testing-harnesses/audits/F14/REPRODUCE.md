# F14 reproduce

Worktrees (detached): `git worktree add --detach wt27 e8e86c5`, `wt28 57b83ea`, `wthead a8fc90b`. Go 1.27.0.
F8's harness is `testing-harnesses/audits/F8/code` on `audit/df-f7-f14` (needs curl with `--aws-sigv4`, python3, root for the eacces variant).

```sh
cd wt27 && go build -o zeros3-e8e86c5 .
# F8-001 recheck (each variant on its own ports; stop leftover servers between runs)
for v in eacces magic nosidecar; do ZBIN=$PWD/zeros3-e8e86c5 W=$(mktemp -d) BPORT=19401 LPORT=19501 bash $F8/e1_collect_failopen.sh $v; pkill -f 'zeros3-e8e86c5 serve'; done
# F8-002 recheck
ZBIN=$PWD/zeros3-e8e86c5 W=$(mktemp -d) BPORT=19411 LPORT=19511 bash $F8/e2_fscopy_backup.sh
# F14-001: lost stub+sidecar (one), emptied cold packs dir (all)
F8=$F8 ZBIN=$PWD/zeros3-e8e86c5 W=$(mktemp -d) BPORT=19421 LPORT=19521 bash $F14/code/x3_collect_lost_stub.sh one
# Patch: control run, then patched run: exact commands in patches/MANIFEST.md
# Gates and patch fit
bash $F14/code/gates_recheck.sh wt28
AUDITS=<audit>/testing-harnesses/audits bash $F14/code/apply_matrix.sh wt27 wt28 wthead
```

Expected outputs are the receipts in `raw/recheck/`, `raw/p1/`, `raw/patch_apply_matrix.txt`, `raw/df28_f10tests.txt`.
F10 tests at DF28: `git apply --include='*_test.go' F10/patches/F10-00{1,2}*.patch` in `wt28`, then
`ZEROS3_F10_SPACE_DIR=<dir on a 128 MiB tmpfs> go test -count=1 -run '^(TestF10PlanCacheYieldsAtFloor|TestF10PlanCacheReclaimsUnusedEntries|TestDF28.*|TestDF24.*|TestAuthorityPlanCacheNeverHidesPhysicalCorruption)$' .`
