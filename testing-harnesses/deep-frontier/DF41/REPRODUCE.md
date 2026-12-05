# Reproduce DF41

Needs Go 1.27.0 (go.mod), Python 3, curl and the npm registry; ~3 GB scratch; 4 vCPU.

```bash
D=$PWD/testing-harnesses/deep-frontier/DF41; S=/path/to/scratch; mkdir -p $S/bin
# engines: base = DF40 close, cand = DF41 (research test files are build-tagged copies in $D/code)
for B in base:71441eeb cand:<DF41 close>; do n=${B%%:*}; git worktree add --detach $S/bw-$n ${B#*:}
  cp $D/code/zeros3_df41*_test.go $D/code/zeros3_f19*_test.go $S/bw-$n/
  (cd $S/bw-$n && go test -tags 'df41 f19' -c -o $S/bin/df41-$n.test .); done
(cd $S/bw-cand && CGO_ENABLED=0 go build -trimpath -o $S/bin/z3 zeros3.go && go test -tags f19 -c -o $S/bin/f19.test .)
# frozen holdout
python3 -I $D/code/fetch_df41.py $S/h41 h41          # check against raw/h41/manifest-h41.tsv
python3 -I $D/code/make_trace.py $S/h41/manifest-h41.tsv h41 $S/h41/trace-h41.tsv
S=$S BIN=$S/bin C=$D/code CORPUS=$S/h41 SPLIT=h41 OUT=$S/out REPS=2 FAMS="rsp-node esw-wasm sass-js mdi-json" \
  bash $D/code/ab_h41.sh
python3 -I $D/code/summarize.py $S/out               # rule table
# development (F19 splits): F19's fetch_f19.py / make_trace.py from audit/df-f7-f14 4e8644d, then the same script
# with SPLIT=dev|holdout (whole-store lanes) or FAMS=esb-elf WHOLE=0 (the lock-in reproduction).
# one store's planner view:  DF41_STORE=<store> $S/bin/df41-cand.test -test.run TestDF41Diag -test.v
```
Phase C: `code/coldrun.sh` (cold economics, edit paths at the top), `TestDF41FamilyCost` (work map).
