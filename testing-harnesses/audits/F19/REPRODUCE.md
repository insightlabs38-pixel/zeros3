# Reproduce F19

Needs: Go (the root go.mod's go 1.27.0; the go command downloads it), Python 3, curl and network access to the npm
registry. About 2 GB of disk; 4 vCPU. The scripts in code/ use the F19 working layout (`/home/user/bin`,
`/home/user/corpus`, `/home/user/run`, raw/ next to code/); change the paths at their top for another layout. No
engine source is modified: the research code is build-tagged test files.

```bash
A=$PWD/testing-harnesses/audits/F19      # on audit/df-f7-f14
W=/tmp/f19; mkdir -p $W/bin
git worktree add --detach $W/eng 195bb29bddad93460d34be24b7adeec53f66a140
(cd $W/eng && go build -o $W/bin/zeros3-df32 . &&
  cp $A/code/zeros3_f19_test.go $A/code/zeros3_f19_read_test.go $A/code/zeros3_f19_excl_test.go . &&
  go test -tags f19 -c -o $W/bin/zeros3-f19b.test .)    # F19 used f19b (lanes) and f19c (+ excl); same lane code

# inputs: dev first; holdout only after reading HOLDOUT.md (checked against raw/manifest-*.tsv)
python3 -I $A/code/fetch_f19.py $W/corpus dev
python3 -I $A/code/make_trace.py $W/corpus/manifest-dev.tsv dev $W/corpus/trace-dev.tsv
grep -v $'\tprune\t' $W/corpus/trace-dev.tsv > $W/corpus/trace-dev-noprune.tsv

# one lane by hand: replay the trace in process, then drain a copy CDC-only and with optimize, read everything back
F19_ACTION=ard F19_GATE=0.05 F19_TRACE=$W/corpus/trace-dev.tsv F19_CORPUS=$W/corpus F19_SPLIT=dev \
  F19_STORE=$W/st-ardg F19_LANE=ardg F19_OUT=$W/trace.jsonl GOGC=25 \
  $W/bin/zeros3-f19b.test -test.run '^TestF19Trace$' -test.count=1 -test.timeout 0
F19_READTEST=$W/bin/zeros3-f19b.test F19_TRACE=$W/corpus/trace-dev.tsv \
  python3 -I $A/code/drain.py $W/bin/zeros3-df32 $W/st-ardg $W/w $W/drain.jsonl ardg full
```

Batches as run (sequentially; never two lanes at once): `code/run_dev.sh` (whole-store dev lanes with per-epoch
snapshots; `LANES`, `TRACE`, `SPLIT`, `TAG`, `R`, `T` env), `code/run_fam.sh` (per-family cost map; `GROUPS_`;
`TRACE=.../trace-dev-noprune.tsv TAG=dev-noprune GROUPS_=esb-elf` for the no-prune control), `code/run_holdout.sh`
(the frozen holdout: both). Tables: `python3 -I code/summarize.py raw dev|holdout`, `python3 -I code/fam_table.py raw
dev|holdout`.

Exploratory arms after the holdout: `code/run_excl.sh` (scope lists from `code/excl_scopes.py TRACE RECEIPTS DIR`:
holdout from raw/trace-holdout.jsonl, dev from raw/fam-trace-dev.jsonl; repeats with `ARMS="all excl" DRAIN=0
SFX=-r2`), table `python3 -I code/excl_table.py raw`; `code/run_repair.sh` (revert -all + full drain of each epoch
store). Severe rechecks: F18's `code/recheck_severe.sh` and `code/recheck_f8001.sh` with the 195bb29 binary (they
call the F8 and F14 reproducers unchanged). Findings and handoff tables: `code/make_findings.py .`,
`code/make_handoff.py .`; manifest `code/make_manifest.py .`.
