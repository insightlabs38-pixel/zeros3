# Reproduce F18

Needs: Go (the root go.mod's go 1.27.0; the go command downloads it), Python 3, network access to the npm
registry; zstd and xdelta3 (Debian packages) and restic 0.17.3 (GitHub release, sha256 `5097faed...`) only for the
external controls. About 2 GB of disk for dev; 4 vCPU. Paths below are examples.

```bash
A=testing-harnesses/audits/F18          # on audit/df-f7-f14
W=/tmp/f18; mkdir -p $W/bin $W/raw $W/stores
git worktree add --detach $W/base 48f26a382e7d17e25d8c103a8df2f68284f38b4a
git worktree add --detach $W/exp  48f26a382e7d17e25d8c103a8df2f68284f38b4a
git worktree add --detach $W/adapt 48f26a382e7d17e25d8c103a8df2f68284f38b4a
git worktree add --detach $W/gate 48f26a382e7d17e25d8c103a8df2f68284f38b4a
(cd $W/base && go build -o $W/bin/zeros3-base .)
(cd $W/exp && git apply $OLDPWD/$A/patches/F18-research-hooks.patch && go build -o $W/bin/zeros3-hook .)
(cd $W/gate && git apply $OLDPWD/$A/patches/F18-research-gate.patch && cp $OLDPWD/$A/code/zeros3_f18_*_test.go . &&
  go build -o $W/bin/zeros3-gate . && go test -tags f18 -c -o $W/bin/f18.test .)
(cd $W/adapt && git apply $OLDPWD/$A/patches/F18-001_adaptive_soft_limit.patch && go build -o $W/bin/zeros3-adapt .)

# inputs (dev; holdout only after reading HOLDOUT.md)
python3 -I $A/code/fetch_f18.py $W/corpus dev
F18_CORPUS=$W/corpus F18_SPLIT=dev F18_STORE=$W/stores/dev-ingest F18_OUT=$W/raw/ingest.jsonl \
  $W/bin/f18.test -test.run TestF18Ingest -test.count=1 -test.timeout 0

# one lane: label, environment, optimize flags (sequential; never two lanes at once)
$A/code/run_matrix.sh $W/bin/zeros3-base $W/stores/dev-ingest $W/raw/lanes.jsonl \
  'cdc|F18_NOOPT=1|' 'default||' 'limoff|GOMEMLIMIT=off|' 'lim640|GOMEMLIMIT=640MiB|'
$A/code/run_matrix.sh $W/bin/zeros3-adapt $W/stores/dev-ingest $W/raw/lanes.jsonl 'adapt-default||'
python3 -I $A/code/summarize.py <CDC final allocation> $W/raw/lanes.jsonl
```

Knob, hook and read-back lanes: `code/run_dev_batch2.sh` (expects `bin/`, `stores/`, `corpus/`, `raw/` next to
`code/`). Profile: `ZEROS3_F18_CPUPROFILE=out.pprof` on `zeros3-hook`/`zeros3-prof`, then
`go tool pprof -top -cum`. Pricing: `F18_CORPUS=... F18_SPLIT=dev F18_OUT=... f18.test -test.run TestF18Price`.
Controls: `python3 -I code/controls.py CORPUS dev OUT.jsonl WORKDIR`; `code/restic_lane.sh restic CORPUS dev WORK OUT`.

Scripts expect `bin/`, `stores/`, `corpus/`, `raw/`, `ext/restic` next to `code/` (the F18 working layout):
`code/run_dev_batch2.sh` .. `run_dev_batch5b.sh` (knobs, hooks, gates, per-family lanes), `code/run_controls_dev.sh`
(zstd/xdelta3/restic controls, then `code/recheck_severe.sh` for F8-002 and F14-001), `code/recheck_f8001.sh`
(F8-001), and `code/run_holdout.sh` (fetch, ingest, every lane frozen in HOLDOUT.md, pricing, chain model,
controls). Evaluate: `python3 -I code/holdout_eval.py raw` (H-1..H-8), `python3 -I code/fam_summary.py
raw/holdout-fam.jsonl`, `python3 -I code/price_analyze.py raw/price-holdout.jsonl`. Gate binary: `ZEROS3_F18_GATE=est<K>|loc`
`ZEROS3_F18_ADDNEXT=N`, `ZEROS3_F18_ADDROOT=1` and `ZEROS3_F18_LEVELSTART=1` (unset = the engine's behaviour).
Post-holdout exploration: `code/run_explore.sh`, `code/run_explore2.sh`, then `python3 -I code/explore_eval.py raw`.
Second holdout: `code/run_holdout2.sh` (fetch, ingest, the lanes frozen in HOLDOUT.md), then
`python3 -I code/holdout2_eval.py raw` (R2-1..R2-5). Root decomposition: `code/run_rootsplit.sh SCRATCH`,
`code/root_block_ctl.sh SCRATCH`, `python3 -I code/root_prev_ctl.py SCRATCH` (receipts raw/rootsplit.jsonl).
Ledgers: `python3 -I code/make_findings.py OUTDIR code/findings_fill.json` writes FINDINGS.tsv/.jsonl and
`python3 -I code/make_frontier.py FRONTIER_QUEUE.tsv` the queue. `code/recheck_f8001.sh` needs a scratch directory
that uid 65534 can traverse (the eacces variant runs collect as that user). `code/publish.sh` and
`code/make_manifest.py` are the publication helpers. The oracle lane (`-algorithm oracle`) is not part of any
script: on ts-js it ran past a 10.5 min time box.
