# DF44 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF44/code
git worktree add $S/base 1d9128d                                       # DF43 incumbent
python3 -I $C/fetch_df44.py $S/h44 h44                                  # fresh holdout (npm, sha512-checked)
for t in . $S/base; do cp $C/zeros3_f16_cost_test.go.txt $t/zeros3_f16_cost_test.go
  cp $C/zeros3_df35_preset_test.go.txt $t/zeros3_df35_preset_test.go; done
go test -tags f16cost -c -o $S/cand.test . ; (cd $S/base && go test -tags f16cost -c -o $S/base.test .)
# edit S= in ab.sh, then:
F16_COLD=1 $C/ab.sh $S/h44r $S/h44 3 H44-svg H44-ant H44-estk H44-units H44-wasm H44-rnd synth:30000:768:44
python3 $C/rules44.py $S/h44r-base.jsonl $S/h44r-cand.jsonl            # raw/h44/rules.txt
# Phase A profiles: add F16_MAINTPROF=file.pb / F16_COLDPROF=file.pb to one lane
# decode-cost lab: cp $C/zeros3_df44lab_test.go.txt zeros3_df44lab_test.go; DF44_ROOT=$(go env GOROOT)/src/cmd \
#   go test -tags df44lab -run TestDF44LabDecodeCost -v .
python3 $C/mutants.py . $S                                              # raw/mutants
$C/flake.sh 25   # (4 concurrent copies) B4 hook flake on q-base.test / q-cand.test (go test -c in each tree)
```
Unit tests and fuzz: `go test -count=1 -run TestDF44 .`; `go test -run X -fuzz FuzzDF44PreparedDeflate -fuzztime 60s .`
Qualification: `scripts/validate.sh fast`; `Q_OUT=testing-harnesses/deep-frontier/DF44/raw/qual T1_TIMEOUT=40m
Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`; `Q_ACK=testing-harnesses/deep-frontier/DF44/raw/ack-authority.tsv
Q_OUT=testing-harnesses/deep-frontier/DF44/raw/authority T1_TIMEOUT=40m scripts/validate.sh authority`; then
`python3 testing-harnesses/z4/c1/g1_ledger.py OUT.json --evidence raw/authority/authority.json raw/authority/authority-native.json`
(the receipts are gzipped). Race: see LEDGER.
