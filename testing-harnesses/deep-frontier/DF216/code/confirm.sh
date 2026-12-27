cd /home/user/df216; P=/home/user/venv/bin/python
$P code/bench.py ho/s2 $(cat ho/s2.tree) 2 raw/confirm.jsonl 3 one,dp:2x4,tp:8 cand2-indep,cand2-group > raw/confirm.log 2>&1
$P code/bench.py ho/sw $(cat ho/sw.tree) 2 raw/confirm-w.jsonl 3 one,tp:2 cand2-indep,cand2-group > raw/confirm-w.log 2>&1
for r in 1 2; do bash code/serve.sh /home/user/bin/zeros3-cand2 ho/s2 9216; $P code/lab.py http://127.0.0.1:9216 $(cat ho/s2.tree) 2 dp:2x4 group cancel=3:20 resume=1 check=ho/h2/step-2.pt >> raw/confirm-cut.jsonl 2>> raw/confirm-cut.check; done
bash code/serve.sh - x 9216; echo DONE > raw/confirm.done
