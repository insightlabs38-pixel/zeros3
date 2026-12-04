# F17 reproduce

Host used: Linux x86_64, 4 cores, go1.27.0, Python 3 with numpy 2.5.5 and highspy 1.16.1 (HiGHS MILP; installed
from PyPI in a venv as an external solver control, outside the engine). Paths below are the ones used; any
scratch directory works.

## 1. Engine worktree (detached, exact source)
```
git worktree add --detach ../eng 89cf2f4
cd ../eng
git apply <F17>/patches/F17-research-pinfree.patch        # research hooks; default behaviour unchanged
git apply <F17>/patches/F17-df27-family-subset.patch      # DF27 lane only
cp <F17>/code/zeros3_f17_ctx_test.go <F17>/code/zeros3_f17_life_test.go .
cp <F15>/code/zeros3_f15_prime_test.go .                  # Track A reuses F15's LZRC priming helpers (f15bench tag)
go vet -tags 'f17ctx f15bench' . && go test -c -tags 'f17ctx f15bench' -o bin/f17ctx2.test .
go vet -tags f17life . && go test -c -tags f17life -o bin/f17life3.test .
go test -c -o bin/df27.test .
```

## 2. Inputs (public registries; nothing proprietary is committed)
```
python3 code/fetch_f17.py dev        # npm/PyPI/jsdelivr dev panel -> corpus/ + manifest-dev.tsv (raw/manifest-dev.tsv)
python3 code/fetch_f17.py dev2       # jquery 18 and vue 16 releases -> corpus2/ (raw/manifest-dev2.tsv)
python3 code/fetch_f17.py holdout    # frozen holdout (HOLDOUT.md) -> holdout/ (raw/manifest-holdout.tsv)
```
Every file is checked against the manifest's SHA-256 by the harnesses before use.

## 3. Track A (dictionary facility location)
```
code/run_ctx.sh jsonA npmA binA "mixA=npmA+jsonA+binA"     # matrices + solves (dev)
code/run_ctx_eval_dev.sh                                    # decode-verified evaluation (dev)
code/run_ctx_hold.sh H17-npm H17-json H17-bin "H17-mix=H17-npm+H17-json+H17-bin"   # holdout, size guard k=2 built in
```
Receipts: raw/ctx-matrix.jsonl, raw/ctx-solve-v2.jsonl (raw/ctx-solve.jsonl is the first run, superseded: its
greedy-ls-M swap could exceed M), raw/ctx-eval-dev.jsonl, raw/holdout/ctx-*.jsonl.

## 4. Track B (dependency lifetime) and the stranding screen
```
code/run_life.sh units npmA all unit                        # npmA, alternate packages
code/run_units_pf.sh jq-ver oldest; code/run_units_pf.sh ts-js oldest   # base and research start, oracle reported
code/run_b_hold.sh                                          # holdout B-H1..B-H4
python3 code/strand_screen.py raw/strand-screen.jsonl 2 ts-js:<corpus>:manifest-dev.tsv:4 \
  H17-ver:<holdout>:manifest-holdout.tsv:6 jq-ver:<corpus>:manifest-dev.tsv:8 \
  jq-roll:<corpus2>:manifest-dev2.tsv:18 vue-roll:<corpus2>:manifest-dev2.tsv:16
```
The screen calls `bin/f17life2.test` (same source as f17life3 without the incumbency knobs).

## 5. Track C (rolling retention)
```
code/run_roll.sh jq-roll 4 1; code/run_roll.sh vue-roll 4 1             # base and research start
code/run_roll_alg.sh jq-roll 4 1 oracle; code/run_roll_alg.sh vue-roll 4 1 oracle
code/run_hyst.sh                                                        # incumbency knobs (raw/roll-hyst.jsonl)
code/run_df27.sh                                                        # DF27 lifecycle, caniuse-json only
```

## 6. Patch checks
```
git worktree add --detach ../pat 89cf2f4 && cd ../pat && git apply --check <F17>/patches/F17-research-pinfree.patch
git apply <F17>/patches/F17-research-pinfree.patch && go vet . && code/run_pat_tests.sh   # targeted suites, start off and on
```
