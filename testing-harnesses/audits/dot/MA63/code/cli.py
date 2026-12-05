#!/usr/bin/env python3
import json,hashlib,os,shutil,subprocess,time,csv
from pathlib import Path
base=Path.cwd()
tmp=base/"tmp"
def run(v,n):
   path=tmp/f"cli-{v}-{n}"
   cmd=[str(tmp/f"zeros3-{v}"),"authority","optimize","-store",str(path),"-archive","-apply","-reuse-analysis","-no-rep","-no-delta","-workers","1"]
   start=time.perf_counter_ns()
   out=subprocess.run(cmd,capture_output=True,check=True,timeout=90)
   elapsed=time.perf_counter_ns()-start
   r=json.loads(out.stdout)
   interesting={k:r.get(k) for k in ("cdc_only","current","local","planned","changes","applied","failed","bridges","retired","written")}
   if r.get("applied") or r.get("failed") or r.get("changes"):
       raise ValueError(f"memo fixture was not a no-change plan {v}/{n}")
   return elapsed,r.get("analysis_reused",False),hashlib.sha256(json.dumps(interesting,sort_keys=True).encode()).hexdigest()
print("case\tmode\trep\telapsed_ns\treused\tstate\tfile_B")
expected={}
for n in (16,640):
  for v in ("stock","memo-exe","memo-both"):
    path=tmp/f"cli-{v}-{n}"
    shutil.copytree(tmp/f"memo-fixture-{n}",path)
    t,reused,h=run(v,n)
    assert not reused,(v,n)
    expected.setdefault(n,h)
    assert expected[n]==h
    print(n,v,0,t,int(reused),h,(tmp/f"zeros3-{v}").stat().st_size,sep="\t",flush=True)
for i in range(1,7):
  affinity={2} if i%2 else {5}
  os.sched_setaffinity(0,affinity)
  order=("stock","memo-exe","memo-both") if i%2 else ("memo-both","memo-exe","stock")
  for n in (16,640):
    for v in order:
       t,reused,h=run(v,n)
       assert reused and expected[n]==h,(v,n,reused,h)
       print(n,v,i,t,int(reused),h,(tmp/f"zeros3-{v}").stat().st_size,sep="\t",flush=True)
