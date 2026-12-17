# DF45 reproduce

```sh
S=/path/to/scratch; C=testing-harnesses/deep-frontier/DF45/code
# guard and behaviour tests (the guard type-checks zeros3.go with go/types, ~3 s)
go test -count=1 -run 'TestDF45|TestDF24|TestDF28' .
ZEROS3_PRODUCER_UPDATE=1 go test -count=1 -run 'TestDF45ProducerIdentity$' .   # after a producer change
# Phase A retrospective over release sources (each DFnn close commit's zeros3.go in $S/rel)
cp $C/zeros3_df45_retro_test.go.txt zeros3_df45_retro_test.go
DF45_RETRO="DF24=$S/rel/0b01148e.go ... DF44=$S/rel/f59a37a6.go" go test -tags df45retro -run TestDF45Retro -v .
rm zeros3_df45_retro_test.go          # raw/phaseA/retro-final.tsv; screening tool: code/closure (go run . -cut ...)
# timeline: variants A A2 B C D + applier (from the repository root)
$C/build_variants.sh $S
python3 -I $C/fetch_df45.py $S/corpus dev && python3 -I $C/make_trace.py $S/corpus/manifest-dev.tsv $S/trace-dev.tsv
$C/lanes.sh $S/out/dev $S/trace-dev.tsv $S/corpus $S/bin $S/run 2 "prod exe off val1 ref1"
python3 -I $C/summarize.py $S/out/dev
# frozen holdout
python3 -I $C/fetch_df45.py $S/h45 holdout && python3 -I $C/make_trace.py $S/h45/manifest-holdout.tsv $S/trace-h45.tsv
$C/holdout.sh $S/out/h45 $S/trace-h45.tsv $S/h45 $S/bin $S/runh && python3 -I $C/rules45.py $S/out/h45
```
Controls: `ZEROS3_PLAN_CACHE_IDENTITY=exe` (DF24-DF44 identity), `ZEROS3_PLAN_CACHE_EVICT=refuse` (DF28 rule),
`ZEROS3_PLAN_CACHE=off|<MiB>`. Qualification: `scripts/validate.sh fast`;
`Q_OUT=testing-harnesses/deep-frontier/DF45/raw/qual T1_TIMEOUT=40m Q_UPDATE_COSTS=1 scripts/validate.sh root-qualify`;
`Q_OUT=testing-harnesses/deep-frontier/DF45/raw/authority T1_TIMEOUT=40m scripts/validate.sh authority`, then
`python3 testing-harnesses/z4/c1/g1_ledger.py OUT.json --evidence raw/authority/authority.json raw/authority/authority-native.json`.
