# DF46 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF46/code
git worktree add $S/base 04e574d                                     # DF45 incumbent
python3 -I $C/fetch_df46.py $S/h46 h46; python3 -I $C/fetch_df46.py $S/h46b h46b   # npm, sha512-checked
for t in . $S/base; do cp $C/zeros3_f16_cost_test.go.txt $t/zeros3_f16_cost_test.go
  cp testing-harnesses/deep-frontier/DF44/code/zeros3_df35_preset_test.go.txt $t/zeros3_df35_preset_test.go; done
cp $C/zeros3_df46knob_test.go.txt zeros3_df46knob_test.go                    # m1 arm switch (F16_NOCARRY=1)
go test -tags f16cost -c -o $S/cand.test . ; (cd $S/base && go test -tags f16cost -c -o $S/base.test .)
S=$S $C/abc.sh $S/h46br/h46b $S/h46b 3 H46b-cjs H46b-biome H46b-roboto H46b-rnd synth:20000:768:4647
python3 $C/rules46.py $S/h46br/h46b                                          # raw/h46b/rules.txt
```
- Dev panel: `python3 -I $C/mkdev.py $S/dev46 $(go env GOROOT) $S/zbin` (zbin = `go build` of zeros3.go at
  1d9128d, f59a37a, 04e574d, plus each source as `z-<sha>.go`). H44-units: `$C/fetch.py $S/h44 h44units`.
- Phase A A/A: `F16_TRACE=$S/tr F16_COLD=1 F16_MAINT=1` on the incumbent N times; `$C/cmptr.py a.tsv b.tsv`.
  Cold profile: `F16_COLDPROF=file.pb`. Selection screen: copy `$C/zeros3_df46lab_test.go.txt` to the root as
  `zeros3_df46lab_test.go`, then `DF46_CORPUS=$S/dev46 DF46_FAMILY=H44-units go test -tags df46lab -run TestDF46LabSelect -v .`
- Unit tests: `go test -count=1 -run TestDF46 .` (transport, damage refusal, families, consolidation floor,
  guarded keep, lead order, deterministic layout, real SIGKILL at four cuts).
- Qualification: `scripts/validate.sh fast`; `Q_OUT=testing-harnesses/deep-frontier/DF46/raw/qual T1_TIMEOUT=40m
  Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`; `Q_OUT=testing-harnesses/deep-frontier/DF46/raw/authority
  T1_TIMEOUT=40m scripts/validate.sh authority`; race: see LEDGER.
