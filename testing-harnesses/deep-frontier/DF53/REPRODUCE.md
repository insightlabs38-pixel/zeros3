# DF53 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF53/code
git worktree add $S/base 804fa8ab                                   # incumbent (DF52 close, zeros3.go b79f37c7)
python3 -I $C/fetch53.py $S/fam dev; python3 -I $C/fetch53.py $S/fam holdout; python3 -I $C/fetch53.py $S/fam holdout2
cp $C/zeros3_df53lab_test.go.txt zeros3_df53lab_test.go; cp $C/zeros3_df53lab_test.go.txt $S/base/zeros3_df53lab_test.go
O=$S/h53b; mkdir -p $O
go test -tags df53lab -c -o $O/labcand.test . && go test -c -o $O/cand.test .; rm zeros3_df53lab_test.go
(cd $S/base && go test -tags df53lab -c -o $O/labbase.test . && rm zeros3_df53lab_test.go && go test -c -o $O/base.test .)
# h53.sh uses code/ru.py (wall/user/sys/maxrss) and DF43's run1.py for the DF39 lanes
SET=holdout2 FAMS="react-dom bootstrap axios rxjs markdown-it" SPECS="5311,1 5312,1 5313,2" P1=5314,1 ML=5315,1 $C/h53.sh $O $S/fam
python3 -I $C/rules53.py $O "react-dom bootstrap axios rxjs markdown-it"   # raw/h53b/rules.txt
# h53 (failed R4): $C/h53.sh $S/h53 $S/fam; python3 -I $C/rules53.py $S/h53
```
- One lab run: `DF53_MANIFEST=m.tsv [DF53_WARM=1] [DF53_PROF=cpu.prof] [DF53_KEEP=dir] labcand.test -test.run '^TestDF53OptLab$'`.
- Phase A synthetic: `ZEROS3_DF39_PROFILE=1 z.test -test.run '^TestDF39IntegratedProfile$' -test.v -test.cpuprofile p`.
- Mutants: `python3 -I $C/mutants53.py . $S/copy-of-repo` (raw/mutants.txt).
- Unit tests: `go test -count=1 -run 'TestDF53|TestDF43|TestDF32|TestDF28|TestDF24|TestDF41|TestB7' .`
- Producer table after an edit of planning code: `ZEROS3_PRODUCER_UPDATE=1 go test -run '^TestDF45ProducerIdentity$' .`
- Qualification: `scripts/validate.sh fast`; `Q_OUT=testing-harnesses/deep-frontier/DF53/raw/qual T1_TIMEOUT=40m
  Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`; `Q_OUT=testing-harnesses/deep-frontier/DF53/raw/authority
  T1_TIMEOUT=40m scripts/validate.sh authority`; race: see LEDGER.
