# DF35 reproduce

```sh
S=/path/to/scratch; git worktree add $S/base 1f2444e        # DF34 incumbent
C=testing-harnesses/deep-frontier/DF35/code
python3 -I $C/fetch_df35.py $S/in dev; for w in holdout holdout2 df35; do python3 -I $C/fetch_df35.py $S/in $w; done
for tree in . $S/base; do cp $C/zeros3_f16_cost_test.go.txt $tree/zeros3_f16_cost_test.go
  cp $C/zeros3_df35_preset_test.go.txt $tree/zeros3_df35_preset_test.go; done
go test -tags f16cost -c -o $S/cand.test . ; (cd $S/base && go test -tags f16cost -c -o $S/base.test .)
for f in D-npm H-json2 H-npm H-ver; do for e in base cand; do
  F16_VERIFY=1 F16_CORPUS=$S/in F16_FAMILY=$f F16_STORE=$S/st F16_OUT=$S/hold-$e.jsonl F16_LANE=v1 F16_MAINT=1 \
    $S/$e.test -test.run 'TestF16Cost$' -test.count=1; done; done
python3 $C/cmp.py $S/hold-base.jsonl $S/hold-cand.jsonl      # raw/holdout-cmp.tsv
# dev budgets: rebuild with smallContextBytes = 8<<10 / 32<<10; synth family: F16_FAMILY=synth:20000:1024:7
```
Unit and lifecycle tests: `go test -count=1 -run 'TestDF35|TestC13|TestDF23' .`
Qualification commands: `raw/qualification.txt`.
