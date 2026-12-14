#!/usr/bin/env python3
from pathlib import Path
from subprocess import run
from concurrent.futures import ThreadPoolExecutor
import argparse,json,os,re,time

def main():
 p=argparse.ArgumentParser()
 p.add_argument("binary",type=Path);p.add_argument("--rep",type=int,default=24)
 p.add_argument("--parallel",type=int,default=6)
 p.add_argument("--procs",type=int,default=1)
 p.add_argument("--one-arm", choices=("stock","fixed"),default=None)
 a=p.parse_args()
 arms={"stock":"TestDF92LooseInventoryConcurrentPublish","fixed":"TestMA3045Fixed"}
 jobs=[(k,i) for i in range(a.parallel) for k in arms if a.one_arm in (None,k)]
 def one(job):
  arm,n=job
  t=time.monotonic()
  r=run([str(a.binary.resolve()),"-test.v","-test.run","^"+arms[arm]+"$","-test.count",str(a.rep),"-test.timeout","240s"],capture_output=True,text=True,env={**os.environ,"GOMAXPROCS":str(a.procs)})
  cases=re.findall(r"^--- (PASS|FAIL): "+arms[arm]+r"\b",r.stdout,re.M)
  if len(cases)!=a.rep:
   raise RuntimeError((arm,n,r.stdout[-1200:],r.stderr[-1500:]))
  if r.returncode!=int("FAIL" in cases):
   raise RuntimeError((arm,n,r.returncode,cases,r.stderr))
  fail=[x.strip() for x in r.stdout.splitlines() if re.search(r"(?:df92_test.go|identity_test.go):\d+:",x) and re.search(r"reclaimed|offered|inventory lacked|writer did not",x)]
  if len(fail)!=cases.count("FAIL") or any("no loose chunk reclaimed" not in x for x in fail):
   raise RuntimeError((arm,n,fail,r.stdout[-1400:]))
  return dict(arm=arm, worker=n, passed=cases.count("PASS"),errors=fail,seconds=round(time.monotonic()-t,3))
 with ThreadPoolExecutor(a.parallel) as pool:
  reports=list(pool.map(one,jobs))
 print(json.dumps(reports,indent=2))
 if any(x["errors"] for x in reports if x["arm"]=="fixed"):
  raise SystemExit(2)
if __name__=="__main__":main()
