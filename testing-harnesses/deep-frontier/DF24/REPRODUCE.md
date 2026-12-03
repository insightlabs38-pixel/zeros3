# Reproduce DF24

Linux amd64, Go 1.27.0, Python 3.11+. Corpora stay outside Git.

```sh
w=/tmp/df24; mkdir -p $w/runs
python3 -I testing-harnesses/deep-frontier/DF20/fetch.py $w/df20     # DF20 histories, SHA-256 checked
git checkout 506c825 && go test -c -o $w/base.test . && git checkout -   # incumbent (DF23 close)
go test -c -o $w/cand.test .

# Correctness (also in the root suite)
go test -count=1 -run '^TestDF24' .
go test -run '^$' -fuzz '^FuzzDF24PlanEntry$' -fuzztime 60s .

# Lifecycle lanes (DF20 harness, unchanged); one at a time on an idle host
run=testing-harnesses/deep-frontier/DF20/run.py
L="ZEROS3_DF20_ROOT=$w/df20 ZEROS3_DF20_PLACE=incremental"
for bin in base cand; do
  env $L ZEROS3_DF20_SET=dev ZEROS3_DF20_POLICY=eager python3 $run $w/runs/r.jsonl $w/runs/$bin-dev-eager.log -- $w/$bin.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 3h
  env $L ZEROS3_DF20_SET=holdout ZEROS3_DF20_POLICY=eager python3 $run $w/runs/r.jsonl $w/runs/$bin-hold-eager.log -- $w/$bin.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 3h
  env $L ZEROS3_DF20_SET=dev ZEROS3_DF20_POLICY=settle ZEROS3_DF20_MAXDELAY=3 python3 $run $w/runs/r.jsonl $w/runs/$bin-dev-settle3.log -- $w/$bin.test -test.run '^TestDF20Lifecycle$' -test.v -test.timeout 3h
done
# controls: cache off, and small budgets (MiB)
env $L ZEROS3_DF20_SET=dev ZEROS3_DF20_POLICY=eager ZEROS3_PLAN_CACHE=off $w/cand.test -test.run '^TestDF20Lifecycle$' -test.v > $w/runs/cand-dev-eager-off.log
for b in 8 24; do env $L ZEROS3_DF20_SET=dev ZEROS3_DF20_POLICY=eager ZEROS3_PLAN_CACHE=$b $w/cand.test -test.run '^TestDF20Lifecycle$' -test.v > $w/runs/cand-dev-eager-b$b.log; done
python3 testing-harnesses/deep-frontier/DF24/summarize.py $w/runs/base-dev-eager.log $w/runs/cand-dev-eager.log

# Scaling control (generated families)
ZEROS3_DF24_SCALE=4,16,64 $w/cand.test -test.run '^TestDF24Scale$' -test.v | grep DF24_SCALE
```
