# DF47 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF47/code
git worktree add $S/base 1c8e7a6                                      # DF46 incumbent
cp $C/zeros3_f16_cost_test.go.txt zeros3_f16_cost_test.go; cp $C/zeros3_df47life_test.go.txt zeros3_df47life_test.go
cp $C/zeros3_df47knob_test.go.txt zeros3_df47knob_test.go
cp testing-harnesses/deep-frontier/DF44/code/zeros3_df35_preset_test.go.txt zeros3_df35_preset_test.go
cp zeros3_f16_cost_test.go zeros3_df35_preset_test.go zeros3_df47life_test.go $S/base/
sed -i 's/ctxCoverWindow/16/' $S/base/zeros3_df47life_test.go
go test -tags f16cost -c -o $S/cand.test . ; (cd $S/base && go test -tags f16cost -c -o $S/base.test .)
python3 -I $C/mkhold47.py $S/h47 $(go env GOROOT)                    # manifest sha256 57fb300b...
S=$S $C/arms47.sh $S/h47r/h47 $S/h47 8 3 H47-crypto H47-small H47-bin H47-rnd synth:8000:640:4711
python3 -I $C/rules47.py $S/h47r/h47.jsonl 0                          # raw/h47/rules.txt
```
- Phase A: DF46 `mkdev.py` panel ($S/dev47) + `code/mkdev47.py`; `F16_TRACE=... F16_MAINT=1 F16_LIFE=1 [F16_COLD=1]`
  with the DF46 harness, then `python3 -I $C/survive.py A.trace B.trace`. Dev arms: `$C/arms.sh`, `$C/sum47.py`.
- Unit tests: `go test -count=1 -run 'TestDF47|TestDF46' .`
- Qualification: `scripts/validate.sh fast`; `Q_OUT=testing-harnesses/deep-frontier/DF47/raw/qual T1_TIMEOUT=40m
  Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`; `Q_OUT=testing-harnesses/deep-frontier/DF47/raw/authority
  T1_TIMEOUT=40m scripts/validate.sh authority`; race: see LEDGER.
