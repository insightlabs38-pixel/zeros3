# Reproduce DF42

Linux amd64, 4 vCPU, Go 1.27.0, ~3 GB scratch W. Unset ambient cloud credentials for every benchmark process.

```sh
export W=/path/to/scratch; D=testing-harnesses/deep-frontier
python3 -I $D/DF42/code/fetch_df42.py $W/panel/h42                      # frozen holdout (FROZEN.md)
python3 -I $D/DF33/code/fetch_holdout.py $W/panel/hold                  # dev: h-bin, h-ver
python3 -I $D/DF41/code/fetch_df41.py $W/panel/df41 h41 && cp $W/panel/df41/manifest-h41.tsv $W/panel/df41/h41/manifest.tsv
TAGS=df33bench,df36bench,b5locality,b1rangeexperiment,df42bench
git worktree add --detach $W/wt-inc 0b19341d && cp $D/DF42/code/zeros3_df42attr_test.go $W/wt-inc/
(cd $W/wt-inc && go build -o $W/zeros3-inc . && go test -tags $TAGS -c -o $W/inc42.test .)
cp $D/DF42/code/zeros3_df42attr_test.go $D/DF42/code/zeros3_df42stats_test.go . && go test -tags $TAGS -c -o $W/cand42.test .
# lanes + signed panel (DF36 harness), then engine-only cells per lane and arm
env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY DF36_CORPUS=$W/panel/h42 DF36_FX=$W/fx42 DF36_SCRATCH=$W/lane42 \
  DF36_BIN=$W/zeros3-inc DF36_OUT=$W/panel.jsonl DF36_VARIANT=inc DF36_KEEP=1 DF36_LANES=opt $W/inc42.test -test.run '^TestDF36Panel$' -test.timeout 0
DF42_STORE=$W/lane42/df36-hz-swc-opt DF42_N=300 DF42_TAG=cand/hz-swc/1 DF42_OUT=$W/attr.jsonl $W/cand42.test -test.run TestDF42Attr
#   filters DF42_CELLS, DF42_ROUTES; DF42_PROFDIR writes a CPU profile per cell
python3 $D/DF42/code/rules.py $W/attr.jsonl; python3 $D/DF42/code/panel_rules.py $W/panel.jsonl $W/attr.jsonl
go test -count=1 -run 'TestDF42' . && python3 $D/DF42/code/mutants.py      # tests, mutants (restores zeros3.go)
```
The full frozen sequence is `code/h42.sh` (paths are the scratch layout above). Qualification: README.
