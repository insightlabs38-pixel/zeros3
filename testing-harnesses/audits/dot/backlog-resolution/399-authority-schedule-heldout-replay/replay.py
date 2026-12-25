#!/usr/bin/env python3
"""Replay exact historical scheduler reservations and ranking offline.
Recorded wall durations are conditional on original co-scheduling; do not
claim predicted wall as real execution. No test/gate policy is changed."""
import csv,json,math,heapq,statistics,sys
from pathlib import Path
root=Path(__file__).parent
normal=json.loads((root/"normal-df103.json").read_text())
def read(name):
 with (root/name).open() as f:
  header=f.readline(); cols=f.readline()
  rows=list(csv.reader(f,delimiter='\t'))
 assert all(x[0] in ('pass','skip') for x in rows),set(x[0] for x in rows)
 assert len({x[1] for x in rows})==len(rows)
 return {x[1]:float(x[2]) for x in rows}
train=read("df103.tsv");test=read("df106.tsv")
def props(t):
 c=normal.get(t)
 if not c:return 4,256,1.,256
 sec=c['s'];cpu=c.get('cpu',0)
 return sec,max(c.get('rss_mib',0),64),min(1,max(.25,cpu/sec)) if sec>=2 and cpu>0 else 1,max(c.get('disk_mib',0),64)
def predict(t,mode,history):
 n=props(t)[0];a=history.get(t)
 if mode=='normal' or a is None:return n
 if mode=='prior-authority':return a
 if mode=='max-normal-prior':return max(n,a)
 if mode=='geometric-blend':return math.sqrt(max(.01,n)*max(.01,a))
 raise ValueError(mode)
def plan(names,mode,hist):
 heavy=[];small=[]
 for t in names:
  sec=predict(t,mode,hist);_,mem,cpu,disk=props(t)
  if sec>=1:heavy.append(([t],sec,mem,cpu,disk))
  else:small.append(t)
 tests=[];sec=0;mem=0;disk=0
 for t in sorted(small):
  c=predict(t,mode,hist);_,m,_,d=props(t)
  if sec+c>6 and tests:heavy.append((tests,sec,mem,1.,disk));tests=[];sec=0;mem=0;disk=0
  tests.append(t);sec+=c;mem=max(mem,m);disk=max(disk,d)
 if tests:heavy.append((tests,sec,mem,1.,disk))
 return sorted(heavy,key=lambda u:-u[1])
def sim(names,truth,mode,hist,jobs,mb,db,over):
 units=plan(names,mode,hist)
 assert sorted(t for u in units for t in u[0])==sorted(names)
 if any(u[4]>db for u in units):return None
 done=0;at=0.;seq=0;cpu=0.;mem=0;disk=0;active=[];tail_idle=idle=0.;peak=0;peakmem=0;peakdisk=0;starts=len(units)
 while units or active:
  launched=False
  if cpu<jobs-.01:
   i=next((i for i,u in enumerate(units) if cpu+u[3]<=jobs+.76 and (not mem or mem+u[2]<=mb and disk+u[4]<=db)),None)
   if i is not None:
    u=units.pop(i);dur=sum(max(.01,truth[t]) for t in u[0])+over
    cpu+=u[3];mem+=u[2];disk+=u[4];seq+=1
    heapq.heappush(active,(at+dur,seq,u));peak=max(peak,len(active));peakmem=max(peakmem,mem);peakdisk=max(peakdisk,disk);launched=True
  if launched:continue
  if not active:raise AssertionError("unable to dispatch")
  nxt=active[0][0];dt=nxt-at
  if units:idle+=max(0,jobs-len(active))*dt
  else:tail_idle+=max(0,jobs-len(active))*dt
  at=nxt
  while active and active[0][0]<=at+1e-10:
   _,_,u=heapq.heappop(active);cpu-=u[3];mem-=u[2];disk-=u[4];done+=len(u[0])
 assert done==len(names)
 return at,starts,idle,tail_idle,peak,peakmem,peakdisk
print("historical train=DF103",len(train),"holdout=DF106",len(test),"match",len(set(train)&set(test)),"unknown normal",sum(t not in normal for t in test))
for name,actual in [('DF103',train),('DF106',test)]:
 xs=[actual[t]/max(.01,props(t)[0]) for t in actual if t in normal and actual[t]>=.1]
 print(name,"total seconds",round(sum(actual.values()),2),"normal prediction",round(sum(props(t)[0] for t in actual),2),"median ratio",round(statistics.median(xs),2),"p95",round(sorted(xs)[int(len(xs)*.95)],2))
# Retrospective train-order oracle not a heldout claim. Holdout predictions
# never look at DF106 seconds until dispatched; no fit on holdout.
modes=['normal','prior-authority','max-normal-prior','geometric-blend']
print("lane,jobs,mem_mib,disk_mib,overhead_s,mode,modeled_wall,units,idle_queued,tail_idle,peak_processes,peak_reserved_mem,peak_reserved_disk")
for jobs,mb,db in [(2,4096,4096),(4,4096,4096),(4,6144,4096),(8,8192,8192)]:
 for over in [.01,.05,.1]:
  for mode in modes:
   v=sim(list(test),test,mode,train,jobs,mb,db,over)
   if v is None:print("DF106",jobs,mb,db,over,mode,"refused",sep=",")
   else:print("DF106",jobs,mb,db,over,mode,*(round(x,3) if isinstance(x,float) else x for x in v),sep=",")
