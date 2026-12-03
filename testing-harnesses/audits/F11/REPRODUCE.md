# F11 reproduce

All commands assume a clone of zeros3 with Go 1.27.0 on PATH, 4 vCPU, nothing else heavy running.
`$A` = `testing-harnesses/audits/F11` on `audit/df-f7-f14`; `$SRC` = a detached worktree at `e8e86c5`.

## Full suite timing and the fast lane (Part A, F11-001)
```
git worktree add --detach $SRC e8e86c5
cd $SRC/testing-harnesses && go build -o /tmp/t1run ./harness/t1run && cd $SRC
cp testing-harnesses/z4/t1/costs-normal.json /tmp/costs-stale.json; cp /tmp/costs-stale.json /tmp/costs-new.json
/tmp/t1run -mode normal -fresh -update-costs -costs /tmp/costs-new.json -evidence /tmp/t1-full.json
python3 $A/code/analyze_t1.py /tmp/t1-full.json /tmp/costs-stale.json testing-harnesses/z4/t1/steps.sh /tmp/an
/tmp/t1run -mode normal -fresh -fast 1 -costs /tmp/costs-stale.json -evidence /tmp/t1-fast-stale.json   # committed costs
/tmp/t1run -mode normal -fresh -fast 1 -costs /tmp/costs-new.json   -evidence /tmp/t1-fast-new.json     # refreshed costs
```
Expected at e8e86c5: 2104 selected, 1871 pass, 233 skip, 0 fail; fast lane 1995 tests with the committed file, 1817
with the refreshed one. Wall times depend on the machine (ours: `raw/fast_lane.txt`).

## Qualify's own gates at the head (F11-002, F11-003)
```
cd $SRC && gofmt -l . testing-harnesses                       # lists zeros3_fb12_records_test.go
source <(grep "^allowskip=" testing-harnesses/z4/t1/steps.sh)
/tmp/t1run -mode normal -allow-skip "$allowskip" -evidence /tmp/t1-allow.json   # reuses the cached full run
```

## Historical checks (Part B)
```
cd $A/code/funcdiff && go run . -repo <clone> <DF(n-1) close> <DF(n) close>      # raw/testdiff/DFn.tsv
cd $A/code/funcdiff && go run . -repo <clone> -dump 'TestName' <old> <new>       # source of one changed test
cd $A/code/seams && go run . -dir $SRC > seams.tsv
```
Per-test status drift: extract `--- PASS|SKIP|FAIL` lines from `testing-harnesses/deep-frontier/DF20|DF21/raw/
qualification-full.txt.gz` and join with `raw/t1_per_test.tsv` (`raw/status_drift_df20_df21_e8e86c5.txt`).

Mutation checks and cache-exclusion measurements: apply the diff named in each `raw/mutation/*.txt` or
`raw/plancache_exclusion.txt` header to a scratch worktree at e8e86c5 and run the listed `go test -run` line
(`code/run_mutants.sh` does the mutants).

FB08 under -race at two revisions, DF22 resumed totals, a shuffled single-process run of the <=1 s tests and the
FuzzXDeltaEnvelope comparison run one after another from `code/run_checks2.sh SCRATCH` (needs `$SRC` at
/home/user/src, a patched worktree at /home/user/pb and the t1run cache of the full run; edit the paths). By hand:
```
go test -race -count=1 -run '^TestFB08NativeWireSelection$' -v .     # at e8e86c5 and d0f476c: FAIL; without -race: PASS
(cd <worktree@a4fdabf> && go test -count=1 -list '.*' . | grep -cE '^(Test|Fuzz|Example)')   # 2041
go test -run '^$' -fuzz '^FuzzXDeltaEnvelope$' -fuzztime 30s -parallel 4 [-fuzzminimizetime 1x] -test.fuzzcachedir=$(mktemp -d) .
```

## Patches
`patches/MANIFEST.md` lists each patch with its base, the apply check and the verification command.
`code/make_patches.sh <edited worktree> <dir>` regenerates the diffs; `code/verify_patches.sh <clean worktree with all
patches applied> <out>` runs every verification step into `<out>/verify.log` (summary in `raw/patch_verify.txt`).
