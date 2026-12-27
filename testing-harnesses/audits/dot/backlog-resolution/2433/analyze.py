#!/usr/bin/env python3
"""Non-destructive aggregate trace characterization; no raw host identifiers in output."""
import csv, datetime as dt, hashlib, json, pathlib, re, sys
import numpy as np
ROOT=pathlib.Path(sys.argv[1])
EXPECTED={
'D3_metric.csv':'dc8152d04cba3e2957e6f487e0ce45dc79680a1e851c6417f50c3f23a8a7be1d',
'D3_metric_candidates.json':'1a0b56f9c38f06247a455f281f86ecd95954a4b356a7a5332dd1f15bf7478d84',
'ground_truth.csv':'d79736f90604708eb27cbb00d5c6519cacda28a5feb20e6dc28957baacb70747',
}
for n,sha in EXPECTED.items():
 assert hashlib.sha256((ROOT/n).read_bytes()).hexdigest()==sha,n
def seconds(x):return int(dt.datetime.fromisoformat(x).replace(tzinfo=dt.timezone.utc).timestamp())
with (ROOT/'D3_metric.csv').open() as f:
 r=csv.reader(f);header=next(r);rows=list(r)
assert header[0]=='timestamp'
assert json.loads((ROOT/'D3_metric_candidates.json').read_text())==header[1:]
hostmetric=[]
for field in header[1:]:
 m=re.fullmatch(r'host_(.+?)-\d+\.\d+\.\d+\.\d+_(?:node-netstat-Tcp(?:Ext)?|node-sockstat-TCP)-(\w+)',field)
 assert m is not None
 hostmetric.append(m.groups())
hosts=sorted(set(h for h,_ in hostmetric));metrics=sorted(set(m for _,m in hostmetric))
assert len(hosts)==11 and len(metrics)==7 and len(hostmetric)==77
times=np.array([seconds(row[0]) for row in rows],dtype=np.int64)
assert np.all(np.diff(times)>0)
x=np.full((len(rows),len(hosts),len(metrics)),np.nan)
for i,(h,m) in enumerate(hostmetric):
 x[:,hosts.index(h),metrics.index(m)] = [float(row[i+1]) if row[i+1] not in ('','NaN','nan') else np.nan for row in rows]
def get(m):return x[:,:,metrics.index(m)]
def feature(a,b):return np.log1p(1000*np.maximum(0,a)/np.maximum(1,b))
F=np.stack([feature(get('RetransSegs'),get('OutSegs')),np.log1p(np.maximum(0,get('TCPTimeouts'))),feature(get('TCPSynRetrans'),get('PassiveOpens'))],axis=2)
with (ROOT/'ground_truth.csv').open() as f:labels=list(csv.DictReader(f))
first=min(seconds(a['start_time(utc)']) for a in labels)
train=times<first
assert np.sum(train)>100
median=np.nanmedian(F[train],axis=0);mad=np.nanmedian(np.abs(F[train]-median),axis=0)
# Fixed from pre-injection interval; floor avoids inflating sparse zero-baseline metrics.
scale=np.maximum(mad*1.4826,0.25)
z=np.maximum(0,(F-median)/scale)
raw=np.nanmean(F,axis=2)
temporal=np.nanmean(z,axis=2)
# Average within-cohort rank, not anomaly score on the current host's absolute throughput.
def ranks(score):
 diff=score[:,:,None]-score[:,None,:]
 return 1+np.sum(diff<0,axis=2)+0.5*(np.sum(diff==0,axis=2)-1)
peer=ranks(raw)
time_rank=ranks(temporal)
combined=(peer+time_rank)/2
# Past-only EWMA of previous available temporal scores, reset after >10min observed gap.
sm=np.zeros_like(temporal)
for i in range(1,len(times)):
 if times[i]-times[i-1]<=600:sm[i]=0.65*sm[i-1]+0.35*np.nan_to_num(temporal[i-1])
prior_rank=ranks(sm)
all_s={'peer_current_rank':peer,'preperiod_temporal_rank':time_rank,'combined_current_rank':combined,'prior_only_ewma_rank':prior_rank}
for alpha in (0.1,0.65):
 alt=np.zeros_like(temporal)
 for i in range(1,len(times)):
  if times[i]-times[i-1]<=600:alt[i]=(1-alpha)*alt[i-1]+alpha*np.nan_to_num(temporal[i-1])
 all_s[f"prior_ewma_alpha_{alpha}"]=ranks(alt)
print("fixed_baseline_all_zero_median",int(np.sum(median==0)), "of",median.size, "floor_scale_count",int(np.sum(scale==0.25)), "current_temporal_peer_rank_identical",bool(np.array_equal(peer,time_rank)))

assert np.all(np.isfinite(F)),'nonfinite metric'
events_by_kind={}
observed=np.zeros((len(times),len(hosts)),dtype=bool)
for l in labels:
 start=seconds(l['start_time(utc)']);stop=start+int(l['duration'][:-1]);j=hosts.index(l['failure_node'])
 lo,hi=np.searchsorted(times,[start,stop])
 if hi==lo:continue
 observed[lo:hi,j]=True
 events_by_kind.setdefault(l['failure_type'],[]).append((lo,hi,j))
print('input_rows',len(times),'hosts',len(hosts),'metrics',metrics,'pre_injection_rows',sum(train),'events',len(labels),'gaps_gt_1m',int(np.sum(np.diff(times)>60)))
print('events_with_observations', {k:len(v) for k,v in events_by_kind.items()},'labeled_node_samples',int(np.sum(observed)))
for kind,ev in sorted(events_by_kind.items()):
 for name,v in all_s.items():
  # Per event: median rank; term means during the labeled interval, not predictive diagnosis.
  avg=np.array([np.mean(v[a:b,j]) for a,b,j in ev])
  first_r=np.array([v[a,j] for a,b,j in ev])
  print(kind,name,'n',len(ev),'median_event_avg_rank',round(float(np.median(avg)),3),'mean_event_avg_rank',round(float(np.mean(avg)),3),'event_avg_top3',int(np.sum(avg<=3)),'first_observed_top3',int(np.sum(first_r<=3)))
# Prespecified chronological partition, not train/test retuning: each event remains equally weighted.
all_events=sorted(e for group in events_by_kind.values() for e in group)
mid=len(all_events)//2
for name,v in all_s.items():
 for group_name,group in (("early",all_events[:mid]),("late",all_events[mid:])):
  av=np.array([np.mean(v[a:b,j]) for a,b,j in group])
  print("chronological",name,group_name,"n",len(group),"event_avg_top3",int(np.sum(av<=3)), "median_rank",round(float(np.median(av)),3))
print("labeled_simultaneous_multi_node_samples",int(np.sum(np.sum(observed,axis=1)>1)))
for name,v in all_s.items():
 delays=[];miss=0
 for a,b,j in all_events:
  hit=np.flatnonzero(v[a:b,j]<=3)
  if len(hit):delays.append(int(times[a+hit[0]]-times[a]))
  else:miss+=1
 print("within_event_top3",name,"hit",len(delays),"miss",miss,"median_seconds_after_first_observation",int(np.median(delays)) if delays else None,"p90_seconds",int(np.quantile(delays,0.9)) if delays else None)
for name,v in all_s.items():
 print('baseline',name,'mean_rank',round(float(v[train].mean()),3),'top3_fraction',round(float(np.mean(v[train]<=3)),5))
print('Note: this trace is network injection with counters, not disk I/O latency; no causal or production diagnosis claim.')
