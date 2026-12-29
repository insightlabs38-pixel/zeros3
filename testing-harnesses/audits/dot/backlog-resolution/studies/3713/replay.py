"""Pass-boundary cache-retention models using verified physical snapshots.
Not a native eviction policy or an event-level admission simulation.
"""
import collections,hashlib,json,math,pathlib,statistics,sys
def key(e):return chr(e['Kind'])+bytes(e['Key']).hex()
def effective(files):
    small={};loose={}
    for f in sorted(files,key=lambda x:x['Name']):
      name=f['Name']
      if name.startswith('B'):
       for m in f['Members']:
        if m['Tomb']:small.pop(m['Name'],None)
        else:small[m['Name']]=(name,m['Z'])
      else:
       for m in f['Members']:
        if not m['Tomb']:loose[m['Name']]=(name,m['Z'])
    return loose|small
def safe_subset(files,selected,full):
    chosen=set(selected);removed=[]
    # Preserve exact full-snapshot latest physical owner for every exposed key.
    # Removing an older group can expose another predecessor; iterate.
    while True:
      eff=effective([f for f in files if f['Name'] in chosen])
      bad={v[0] for k,v in eff.items() if full.get(k)!=v}
      if not bad:return chosen,eff,removed
      chosen-=bad;removed.extend(sorted(bad))
def greedy(files,budget,score):
    used=0;sel=[]
    for f in sorted(files,key=lambda x:(-score(x),x['Name'])):
      if used+f['Charged']<=budget:sel.append(f['Name']);used+=f['Charged']
    return sel
def knapsack(files,budget,values):
    # Optimistic exact whole-group count oracle on observed future eligible keys.
    step=4096;cap=budget//step;dp=[(0,()) for _ in range(cap+1)]
    for f in files:
      n=math.ceil(f['Charged']/step);v=values[f['Name']]
      if n>cap:continue
      for j in range(cap,n-1,-1):
       prev,sel=dp[j-n]
       if prev+v>dp[j][0]:dp[j]=(prev+v,sel+(f['Name'],))
    return max(dp,key=lambda x:x[0])
def main():
    base=pathlib.Path(sys.argv[1]);trace=json.load(open(base/'trace.json'));snap=json.load(open(base/'physical-snapshots.json'))
    rows=[];history={}
    for i in range(len(snap)-1):
      point=snap[i]['Pass'];files=snap[i]['Files'];full=effective(files)
      assert len(full)==[99,197,197,288,345][i],(point,len(full))
      past=[(j,e) for j,e in enumerate(trace) if e['Pass']<=point];future=[e for e in trace if e['Pass']==point+1]
      last={key(e):j for j,e in past if e['Act'] in ('hit','miss','prepared-put')}
      costs=collections.defaultdict(list);kind_cost=collections.defaultdict(list)
      for _,e in past:
       if e['Act']=='prepared-put' and not e['Ambiguous'] and e['Elapsed']>0:
        costs[key(e)].append(e['Elapsed']);kind_cost[chr(e['Kind'])].append(e['Elapsed'])
      cost=lambda k:statistics.median(costs[k]) if costs[k] else statistics.median(kind_cost[k[0]]) if kind_cost[k[0]] else 0
      counts=collections.Counter();first={};changed=set()
      for e in future:
       k=key(e)
       if e['Act'] in ('hit','miss') and k not in first:first[k]=e['Act']
       if e['Act'] in ('miss','prepared-put'):changed.add(k)
       if e['Act']=='hit' and k in full and first.get(k)=='hit' and k not in changed:counts[k]+=1
      eligible={k for k in counts}
      by=collections.defaultdict(set)
      for k,(owner,z) in full.items():by[owner].add(k)
      charge=sum(f['Charged']for f in files)
      values={f['Name']:sum(1 for k in by[f['Name']] if k in eligible) for f in files}
      for frac in (.25,.5,.75,1):
       budget=math.floor(charge*frac)
       scores={
       'file-name-recency':lambda f: int(f['Name'][1:17],16) if f['Name'].startswith('B') else 0,
       'observed-key-recency':lambda f:max((last.get(k,-1) for k in by[f['Name']]),default=-1),
       'count-density':lambda f:len(by[f['Name']])/max(1,f['Charged']),
       'past-cost-density':lambda f:sum(cost(k) for k in by[f['Name']])/max(1,f['Charged']),
       'past-cost':lambda f:sum(cost(k) for k in by[f['Name']])}
       m=[]
       for mode,score in scores.items():
        selected=greedy(files,budget,score);safe,eff,dropped=safe_subset(files,selected,full)
        good=eligible&eff.keys()
        m.append(dict(mode=mode,selected=len(safe),charged=sum(f['Charged'] for f in files if f['Name'] in safe),eligible_keys=len(good),eligible_hits=sum(counts[k] for k in good),estimated_prior_preparation_ns=sum(cost(k)for k in good),unknown_cost_keys=sum(not costs[k] for k in good),suppressed_groups=len(dropped)))
       upper,sel=knapsack(files,budget,values);safe,eff,dropped=safe_subset(files,sel,full)
       m.append(dict(mode='future-hit-count-oracle',optimistic_upper=upper,eligible_keys=len(eligible&eff.keys()),eligible_hits=sum(counts[k] for k in eligible&eff.keys()),charged=sum(f['Charged'] for f in files if f['Name'] in safe),suppressed_groups=len(dropped)))
       if frac==1:
        assert all(x['eligible_keys']==len(eligible)for x in m)
       rows.append(dict(pass_boundary=point,next_pass=point+1,full_groups=len(files),full_charged=charge,budget=budget,eligible_unique=len(eligible),eligible_hits=sum(counts.values()),future_first_misses_resident=sum(k in full and act=='miss' for k,act in first.items()),metrics=m))
    print(json.dumps(dict(trace_sha=hashlib.sha256((base/'trace.json').read_bytes()).hexdigest(),physical_sha=hashlib.sha256((base/'physical-snapshots.json').read_bytes()).hexdigest(),rows=rows),indent=2))
if __name__=='__main__':main()
