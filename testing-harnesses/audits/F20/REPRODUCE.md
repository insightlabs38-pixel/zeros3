# Reproduce F20

Needs: Go (the root go.mod's go 1.27.0; the go command downloads it), Python 3, curl and network access to the npm
registry. About 3 GB of disk; 4 vCPU. The scripts in code/ use the F20 working layout (`/home/user/f20/{bin2,bin3,
bin4,corpus,run,raw}`, worktrees under `/home/user/wt/`); change the paths at their top for another layout. Engine
changes are research patches applied in a disposable detached worktree; nothing is pushed.

```bash
A=$PWD/testing-harnesses/audits/F20        # on audit/df-f7-f14
F=/home/user/f20; mkdir -p $F/corpus $F/raw $F/run; cp -r $A/code $F/
# 1. engine series: a87a40f + research patches 1-3, then the perturbation commits (doc, CLI, m1, e3)
git worktree add --detach /home/user/wt/eng a87a40f288f58495b4ec8049522ff31cd2fb4d43
cd /home/user/wt/eng && git am $A/patches/series-a/*.patch && P=$(git rev-parse HEAD) && git am $A/patches/series-b/*.patch
git worktree add --detach /home/user/wt/eng-alt $P     # second path for the other-path builds
# patch 4 on top of series A only:
git worktree add --detach /home/user/wt/eng4 $P && (cd /home/user/wt/eng4 && git am $A/patches/series-c/*.patch)
# set P, DOC, CLI, M1, E3 at the top of code/build_v3.sh to the new SHAs (git am gives new SHAs), then:
sh $F/code/build_v3.sh                  # bin3: e0 e0r e0p e1 e2 e3m e3 and r0 r0p r1 r2 r3 (writes raw/builds-v3.tsv)
# test binaries (applier and F19 read-back) from the patched tree:
(cd /home/user/wt/eng && cp $A/code/zeros3_f20_apply_test.go . && go test -c -tags f20 -o $F/bin3/f20apply.test . &&
  rm zeros3_f20_apply_test.go)         # f19read.test: F19's code/zeros3_f19_read_test.go, built the same way
go build -o $F/bin3/pcident $A/code/pcident  # closure digest tool; code/gen_ident.sh regenerates the constant

# 2. inputs (holdout only after reading HOLDOUT.md; manifests in raw/ to compare)
python3 -I $F/code/fetch_f20.py $F/corpus dev        # F19's dev split
python3 -I $F/code/make_trace_f20.py $F/corpus/manifest-dev.tsv dev $F/corpus/trace-dev.tsv
grep -v $'\tprune\t' $F/corpus/trace-dev.tsv > $F/corpus/trace-dev-noprune.tsv

# 3. one lane by hand (fresh store, per-epoch applier writes + fresh CLI optimize -apply, gc/repack as the trace says)
F20_BIN=$F/bin3 python3 -I $F/code/run_lane.py cur $F/raw/x $F/corpus/trace-dev.tsv $F/corpus dev \
  "0-5:e0,6-8:e0p,9-11:e1,12-14:e2,15-17:e3,18-23:e2"
sh $F/code/verify_lanes.sh $F/raw/x $F/corpus/trace-dev.tsv cur      # read-back of every version + verify -deep
python3 -I $F/code/analyze.py $F/raw/x cur                             # lanes.tsv, epochs.tsv, misses.tsv
```

Batches as run (one lane at a time, never two timed lanes together): `code/batch_a.sh` and `batch_b.sh` used the
patch-2 series (`bin2`, `raw/builds-v2.tsv`: the same scheme without patch 3); `batch_c.sh` (patch 3 and the
reproducible-flag schedule), `chain3.sh` (verify C, holdout `batch_h.sh` + verification, X1 retrospective, poison)
and `chain4.sh` (patch 4 lanes) used bin3/bin4. Then:

```bash
python3 -I $F/code/analyze.py $F/raw/lanes off-cur;  python3 -I $F/code/analyze.py $F/raw/holdout off-cur
python3 -I $F/code/lifetime.py $F/raw/lanes $F/raw/lifetime;  python3 -I $F/code/kindvalue.py $F/raw/lanes
F20_COSTMODEL=byte python3 -I $F/code/cachesim.py $F/raw/lanes $F/raw/cachesim-byte-v2.tsv 4 8 16
python3 -I $F/code/lines_probe.py $F/raw/lines            # registry metadata only (F21 gate)
python3 -I $F/code/holdout_eval.py $F/raw/holdout         # H1-H9 exactly as frozen
python3 -I $F/code/p4_eval.py $F/raw/lanes4 $F/raw/lanes $F/raw/verify_4.log   # patch 4, D12/D12a as frozen
python3 -I $F/code/poison.py $F/raw/poison                # damaged-cache variants (bin2, switches off)
```

Engine tests on the patch-4 tree (after the timed lanes), each switch combination of `raw/tests/plancache-tests.tsv`:

```bash
R='^(TestDF24PlanCache|TestDF28PlanCache|TestDF28SpaceGateTrimsPlanCache|TestAuthorityPlanCacheNeverHidesPhysicalCorruption|TestDF24IncrementalLifecycle)'
(cd /home/user/wt/eng4 && ZEROS3_F20_EVICT=value go test -count=1 -v -run "$R" .)
```

Ledgers (run in this directory): `python3 -I code/make_findings.py .`, `make_handoff.py .`, `make_lifetime_jsonl.py .`,
`make_manifest.py .`.

X1 retrospective: `code/retro_build.sh` builds DF24 to DF39 close releases (tags from the audit branch's DF close
commits) with the `ZEROS3_F20_FIXEXE` line, `retro_snapshot.sh` writes the snapshot with DF24's applier,
`retro_run.py SNAPSHOT OUT` plans it with each release. Digest guard: `code/gen_ident.sh` at each series commit and
compare with the committed constant (`raw/guard/digest-guard.tsv`).
