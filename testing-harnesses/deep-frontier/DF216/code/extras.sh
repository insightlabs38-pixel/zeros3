cd /home/user/df216; P=/home/user/venv/bin/python; T2=$(cat ho/s2.tree); T1=$(cat ho/s1.tree)
one() { bash code/serve.sh /home/user/bin/zeros3-cand $1 9216; shift; $P code/lab.py http://127.0.0.1:9216 "$@"; }
for r in 1 2 3; do for v in plain slow; do
  if [ $v = slow ]; then o="slow=0:50"; else o=""; fi
  one ho/s2 $T2 2 dp:4x2 group buffer=128 $o | $P -c "import json,sys;d=json.load(sys.stdin);d['variant']='$v';d['round']=$r;print(json.dumps(d))" >> raw/ho-slow.jsonl
done; done
one ho/s2 $T2 2 dp:2x4 group cancel=3:20 resume=1 check=ho/h2/step-2.pt >> raw/ho-cut.jsonl 2>> raw/ho-cut.check
one ho/s2 $T2 2 dp:2x4 group cancel=3:20 resume=1 check=ho/h2/step-2.pt >> raw/ho-cut.jsonl 2>> raw/ho-cut.check
$P code/bench.py ho/s2 $T2 1 raw/ho-h2gen1.jsonl 2 tp:8 pin-indep,cand-indep,cand-group > raw/ho-h2gen1.log 2>&1
$P code/bench.py ho/s1 $T1 1 raw/posthoc-prio.jsonl 3 pp:4 cand-indep,cand-group prio=0 > raw/posthoc-prio.log 2>&1
for r in 1 2; do for lay in 4 r2x2; do for rd in boxes group; do
  bash code/serve.sh /home/user/bin/zeros3-cand ho/s2 9216
  $P code/dcp_job.py http://127.0.0.1:9216 ho/h2/step-2.pt $T2 2 $lay $rd 2>/dev/null | $P -c "import json,sys;d=json.load(sys.stdin);d['round']=$r;print(json.dumps(d))" >> raw/ho-dcp.jsonl
done; done; done
bash code/serve.sh - x 9216
echo DONE > raw/extras.done
