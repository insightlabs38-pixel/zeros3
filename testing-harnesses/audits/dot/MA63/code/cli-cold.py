#!/usr/bin/env python3
import json,hashlib,os,shutil,subprocess,tempfile,time
from pathlib import Path
tmp=Path.cwd()/"tmp"
expected={}
print("case\tmode\trep\telapsed_ns\treused\tstate\tfile_B",flush=True)
for i in range(1,7):
   os.sched_setaffinity(0,{3} if i%2 else {4})
   order=("stock","memo-exe","memo-both") if i%2 else ("memo-both","memo-exe","stock")
   for n in (16,640):
     for v in order:
       with tempfile.TemporaryDirectory(prefix="ma63-cold-",dir=tmp) as work:
         store=Path(work)/"fixture"
         shutil.copytree(tmp/f"memo-fixture-{n}",store)
         exe=tmp/f"zeros3-{v}"
         cmd=[str(exe),"authority","optimize","-store",str(store),"-archive","-apply","-reuse-analysis","-no-rep","-no-delta","-workers","1"]
         start=time.perf_counter_ns()
         child=subprocess.run(cmd,capture_output=True,check=True,timeout=90)
         ns=time.perf_counter_ns()-start
         d=json.loads(child.stdout)
         assert not any(d.get(k) for k in ("analysis_reused","applied","failed","changes"))
         state={k:d.get(k) for k in ("cdc_only","current","local","planned","changes","applied","failed","bridges","retired","written")}
         h=hashlib.sha256(json.dumps(state,sort_keys=True).encode()).hexdigest()
         expected.setdefault(n,h)
         assert expected[n]==h
         print(n,v,i,ns,0,h,exe.stat().st_size,sep="\t",flush=True)
