# Reproduce DF36

Linux amd64, 4 vCPU, Go 1.27.0, ~6 GB scratch W. Unset ambient cloud credentials for every benchmark process.

```sh
export W=/path/to/scratch; mkdir -p $W/raw
python3 -I testing-harnesses/deep-frontier/DF33/code/fetch_f15.py $W/panel/f15       # dev (screening)
python3 -I testing-harnesses/deep-frontier/DF33/code/fetch_holdout.py $W/panel/hold  # holdout (FROZEN.md)
TAGS=df33bench,df36bench,b5locality,b1rangeexperiment
git worktree add --detach $W/wt-base fc57e7b && cp zeros3_df36_panel_test.go $W/wt-base/
(cd $W/wt-base && go build -o $W/zeros3 . && go test -tags $TAGS -c -o $W/inc.test .)
go test -tags $TAGS -c -o $W/cand.test .
# signed panel (one variant; DF36_KEEP=1 keeps the lane stores for the engine-only A/B)
env -u AWS_ACCESS_KEY_ID -u AWS_SECRET_ACCESS_KEY DF36_CORPUS=$W/panel/hold DF36_FX=$W/fx DF36_SCRATCH=$W/lane \
  DF36_BIN=$W/zeros3 DF36_OUT=$W/raw/panel.jsonl DF36_VARIANT=cand DF36_KEEP=1 \
  $W/cand.test -test.run '^TestDF36Panel$' -test.timeout 0
#   filters: DF36_FAMILIES, DF36_LANES (hot,opt,cold,remote), DF36_WORKS (prefixes), DF36_REPS,
#   DF36_PROFDIR + DF36_PROF (CPU profile per workload), DF36_RTT_MS + DF36_MBIT (remote shaper)
# engine-only reads of a kept lane (alternate inc/cand)
DF36_STORE=$W/lane/df36-h-ver-opt DF36_N=1500 DF36_SIZE=4096 $W/cand.test -test.run TestDF36RangeProfile -test.v
# summaries
python3 -I testing-harnesses/deep-frontier/DF36/summarize.py $W/raw/hold-engine-ab.txt $W/raw/hold-panel.jsonl
# correctness
go test -count=1 -run 'TestDF36' .
```
Qualification commands and receipts: `raw/qualification.txt`.
