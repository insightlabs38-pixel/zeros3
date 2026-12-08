# DF52 reproduce

```sh
S=/path/to/scratch; D=testing-harnesses/deep-frontier/DF52; export S
git worktree add $S/base e4958a4f                                   # DF51 close (incumbent)
mkdir -p $S/cand && cp go.mod zeros3.go zeros3_*_test.go zeros3_test.go $S/cand/ && cp -r testdata $S/cand/
for d in base cand; do cp $D/code/zeros3_f16_cost_test.go.txt $S/$d/zeros3_f16_cost_test.go
  cp testing-harnesses/deep-frontier/DF44/code/zeros3_df35_preset_test.go.txt $S/$d/zeros3_df35_preset_test.go
  (cd $S/$d && go test -tags f16cost -c -o $S/$d.test .); done
python3 -I $D/code/mkdev52.py $S/dev52 $(go env GOROOT)              # dev cohorts
$D/code/ab52.sh $S/d1 $S/dev52 1 synth:10000:1024:44 D52-enc D52-doc && python3 -I $D/code/sum52.py $S/d1-base.jsonl $S/d1-cand.jsonl
python3 -I $D/code/mkhold52.py $S/h52 $(go env GOROOT)               # frozen holdout inputs
$D/code/ab52.sh $S/h52r $S/h52 3 H52-inc H52-tz H52-mime H52-go H52-bin H52-json H52-rnd
python3 -I $D/code/rules52.py $S/h52r-base.jsonl $S/h52r-cand.jsonl  # raw/h52/rules.txt
python3 -I $D/code/mutants52.py . $S                                 # raw/mutants.txt
```
Tests: `go test -count=1 -run 'TestDF52' .`; fuzz `go test -run X -fuzz FuzzDF52PackLayout -fuzztime 60s -fuzzminimizetime 1x .`
Migration of an existing store: `zeros3 repack -store DIR -apply -pack-format 2` (older builds then refuse it).
Qualification: `scripts/validate.sh fast`; `Q_OUT=$D/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh
root-qualify`; `Q_OUT=$D/raw/authority T1_TIMEOUT=40m scripts/validate.sh authority`; race: see LEDGER.
Source maps after edits: restore the map from the last commit and run DF51 `code/renumber51.py` (both maps).
Producer table after any engine edit: `ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run 'TestDF45ProducerIdentity$' .`
