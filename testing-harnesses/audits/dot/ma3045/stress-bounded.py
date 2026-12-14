#!/usr/bin/env python3
"""Bounded alternative stress lane. Preserve every process receipt as it closes."""
from concurrent.futures import ThreadPoolExecutor,as_completed
from pathlib import Path
import argparse,json,os,re,subprocess,time

def main():
 p=argparse.ArgumentParser()
 p.add_argument("binary",type=Path);p.add_argument("progress",type=Path)
 p.add_argument("--procs",type=int,default=4);p.add_argument("--count",type=int,default=12)
 p.add_argument("--timeout",type=float,default=50.)
 a=p.parse_args()
 cases={"stock":"TestDF92LooseInventoryConcurrentPublish","fixed":"TestMA3045Fixed"}
 def one(arm,trial):
  t0=time.monotonic()
  env={**os.environ,"GOMAXPROCS":"1"}
  cmd=[str(a.binary.resolve()),"-test.v","-test.run","^"+cases[arm]+"$","-test.count",str(a.count),"-test.timeout",f"{int(a.timeout)-5}s"]
  try:
   r=subprocess.run(cmd,capture_output=True,text=True,timeout=a.timeout,env=env)
   output=r.stdout+r.stderr
   rc=r.returncode
  except subprocess.TimeoutExpired as e:
   output=(e.stdout or b"").decode(errors="replace")+(e.stderr or b"").decode(errors="replace")
   rc=124
  outcomes=re.findall(r"^--- (PASS|FAIL): "+cases[arm]+r"\b",output,re.M)
  fails=re.findall(r"^.*no loose chunk reclaimed by the scheduled passes.*$",output,re.M)
  incomplete=(len(outcomes)!=a.count or rc not in (0,1))
  unknown=(len(fails)!=outcomes.count("FAIL"))
  result=dict(arm=arm,trial=trial,pass_count=outcomes.count("PASS"),fail_count=outcomes.count("FAIL"),missing_reclaim=len(fails),
              incomplete=incomplete,unexpected=unknown,elapsed_seconds=round(time.monotonic()-t0,3),exit_code=rc)
  if incomplete or unknown:
   result["tail"]=output[-2200:]
  return result
 reports=[]
 with a.progress.open("w") as progress, ThreadPoolExecutor(a.procs) as pool:
  order=[(arm,i) for i in range(a.procs) for arm in cases]
  for f in as_completed([pool.submit(one,*args) for args in order]):
   x=f.result()
   reports.append(x);progress.write(json.dumps(x,sort_keys=True)+"\n");progress.flush()
 print(json.dumps(sorted(reports,key=lambda x:(x["arm"],x["trial"])),indent=2))
 if any(x["incomplete"] or x["unexpected"] or (x["arm"]=="fixed" and x["fail_count"]) for x in reports):
  raise SystemExit(2)
if __name__=="__main__":main()
