cd /home/user/df216; P=/home/user/venv/bin/python
$P code/bench.py ho/s1 $(cat ho/s1.tree) 1 raw/ho-h1.jsonl 3 one,tp:2,tp:4,dp:2x2,dp:4x2,pp:4 pin-indep,cand-indep,cand-group > raw/ho-h1.log 2>&1
$P code/bench.py ho/sw $(cat ho/sw.tree) 2 raw/ho-h1w.jsonl 3 one,tp:2,tp:4 pin-indep,cand-indep,cand-group > raw/ho-h1w.log 2>&1
$P code/bench.py ho/s2 $(cat ho/s2.tree) 2 raw/ho-h2.jsonl 3 one,tp:4,tp:8,dp:2x4,pp:4 pin-indep,cand-indep,cand-group > raw/ho-h2.log 2>&1
echo DONE > raw/ho.done
