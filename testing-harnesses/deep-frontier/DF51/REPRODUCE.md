# DF51 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF51/code; D47=testing-harnesses/deep-frontier/DF47/code
git worktree add $S/base 75e1846b                                     # DF50 incumbent (zeros3.go de677b0e)
cp $C/zeros3_df51lzrc_test.go.txt zeros3_df51lzrc_test.go             # lab (TestDF51ColdLab/LZRCLab/TrialRegret/TrialMatrix)
cp $D47/zeros3_f16_cost_test.go.txt zeros3_f16_cost_test.go; cp $D47/zeros3_df47life_test.go.txt zeros3_df47life_test.go
cp testing-harnesses/deep-frontier/DF44/code/zeros3_df35_preset_test.go.txt zeros3_df35_preset_test.go
cp $C/zeros3_df51knob_test.go.txt zeros3_df51knob_test.go
cp zeros3_f16_cost_test.go zeros3_df47life_test.go zeros3_df35_preset_test.go zeros3_df51knob_test.go $S/base/
# base lab: drop TestDF51TrialRegret (cand-only symbol) and add df51Encode from zeros3_df51_test.go (build tag df51lab)
go test -tags df51lab -c -o $S/labcand.test .; go test -tags f16cost -c -o $S/lifecand.test .
(cd $S/base && go test -tags df51lab -c -o $S/labbase.test . && go test -tags f16cost -c -o $S/lifebase.test .)
python3 -I $C/mkhold51.py $S/h51 $(go env GOROOT)                     # manifest-h51.tsv sha256 0c204c2d...
FAMDIR=$S/h51 $C/coldab.sh $S/l1.tsv 5 H51-runtime H51-py H51-perl H51-locale H51-bin H51-ndjson H51-rnd
CORPUS=$S/h51 SEED0=5150 $C/churnab.sh $S/l2 8 2 H51-runtime H51-py H51-perl H51-ndjson synth:3000:1500:5151 H51-rnd
python3 -I $C/rules51.py $S/l1.tsv $S/l2.jsonl                        # raw/h51/rules.txt
```
- Dev: `python3 -I $C/mkdev51.py $S/dev51 $(go env GOROOT)`; lifetime arms need `git apply $C/lifetime-cover.patch`
  on fb8e100d and `$C/dev3.sh`/`dev4.sh` (F16_HOLDERS, F16_SLACK, DF51_CORE, F16_NOSCREEN).
- Trial matrices: `DF51_MATRIX=out.jsonl DF51_REGRET=dir1,dir2 DF51_REGRET_MAX=8 labcand.test -test.run
  TestDF51TrialMatrix`; `python3 -I $C/simstage.py out.jsonl`; `python3 -I $C/simproxy.py out.jsonl`.
- Unit tests: `go test -count=1 -run 'TestDF51|TestDF33|TestDF46|TestDF47' .`
- Qualification: `scripts/validate.sh fast`; `Q_OUT=testing-harnesses/deep-frontier/DF51/raw/qual T1_TIMEOUT=40m
  Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`; `Q_OUT=testing-harnesses/deep-frontier/DF51/raw/authority
  T1_TIMEOUT=40m scripts/validate.sh authority`; race: see LEDGER.
