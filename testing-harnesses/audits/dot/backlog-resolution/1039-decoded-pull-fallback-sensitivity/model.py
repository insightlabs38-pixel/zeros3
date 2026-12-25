import pathlib,json,collections,statistics as S,itertools
P=pathlib.Path(__file__).resolve().parent
med=lambda a:S.median(a) if a else 0
rows=[]
for f in sorted(P.glob('*-incpull.jsonl')):
 p=f.name.removesuffix('-incpull.jsonl');split=p.split('-')[0]
 pairs=collections.defaultdict(dict)
 for r in map(json.loads,f.read_text().splitlines()):pairs[r['arm'],r['key'],r['rep']][r['how']]=r
 ix=collections.defaultdict(list)
 for r in map(json.loads,(P/(p+'-pull.jsonl')).read_text().splitlines()):
  if r['phase']=='index':ix[r['arm'],r['key']].append(r)
 for (arm,key,rep),x in pairs.items():
  if set(x)!= {'gz','inc'} or x['inc'].get('skipped'):continue
  a,b=x['gz'],x['inc'];base=arm.rsplit('-from',1)[0];variant=base.split('-')[-1];index=ix[base,key]
  assert a['gz']==b['gz'] and a['key']==b['key']
  r=dict(split=split,family=p,arm=arm,key=key,rep=rep,variant=variant,blob=a['wire'],full_ms=a['wall_ms'],full_req=a['reqs'],inc=b['wire'],inc_ms=b['wall_ms'],inc_req=b['reqs'],fetched=b['fetched'],gz1_model=b['wire_gz1_model'],matched=bool(index))
  if index:r.update(index_ms=med([v['wall_ms'] for v in index]),index_wire=med([v['wire'] for v in index]))
  rows.append(r)
train=[r for r in rows if r['split']=='dev' and r['matched']]
params={}
for v in ('pin','canon','archive'):
 a=[r for r in train if r['variant']==v];assert a
 rem=[(max(0,r['inc_ms']-r['index_ms']),r) for r in a]
 params[v]=dict(full_ms_per_mb=med([r['full_ms']*1e6/max(1,r['blob']) for r in a]),inc_ms_per_mb=med([m*1e6/r['fetched'] for m,r in rem if r['fetched']>1e6]),inc_ms_per_req=med([m/max(1,r['inc_req']-1) for m,r in rem]),samples=len(a))
def link(bytes_,requests,mbps,rtt):
 return bytes_*8/(mbps*1000)+requests*rtt
pairs=[]
for r in rows:
 for mbps,rtt in itertools.product((10,100,1000),(2,20,80)):
  full=r['full_ms']+link(r['blob'],r['full_req'],mbps,rtt)
  inc=r['inc_ms']+link(r['inc'],r['inc_req'],mbps,rtt)
  wirelower=min(r['blob'],r['inc']);compwire=min(r['blob'],r['gz1_model']) if r['gz1_model']>0 else r['blob']
  out=dict(**{k:r[k] for k in ('split','family','arm','key','rep','variant','matched')},mbps=mbps,rtt=rtt,full=full,inc=inc,wirelower=wirelower,compwirelower=compwire,full_wire=r['blob'],inc_wire=r['inc'])
  if r['matched']:
   index=r['index_ms']+link(r['index_wire'],1,mbps,rtt);fallback=full+index
   x=params[r['variant']]
   predicted_full=x['full_ms_per_mb']*r['blob']/1e6+link(r['blob'],r['full_req'],mbps,rtt)
   predicted_remaining=max(x['inc_ms_per_mb']*r['fetched']/1e6,x['inc_ms_per_req']*max(0,r['inc_req']-1))+link(r['fetched'],max(0,r['inc_req']-1),mbps,rtt)
   choose=predicted_remaining*1.15<predicted_full
   wirechoose=r['fetched']+r['index_wire']<r['blob']
   out.update(index=index,fallback_after_index=fallback,oracle_after_index=min(inc,fallback),estimated_policy=inc if choose else fallback,estimated_policy_inc=choose,wire_policy=inc if wirechoose else fallback,wire_policy_inc=wirechoose,oracle_before_index=min(inc,full))
  if r['gz1_model']>0:
   for rate in (50,150,500):
    # Hypothetical additive encode CPU charged for all missing plaintext.
    cost=r['inc_ms']+1000*r['fetched']/(rate*1e6)+link(r['gz1_model'],r['inc_req'],mbps,rtt)
    out['gzip_model_'+str(rate)]=cost
  pairs.append(out)
(P/'matched-pairs.json').write_text(json.dumps(rows,indent=2)+'\n')
(P/'params.json').write_text(json.dumps(params,indent=2)+'\n')
(P/'panel.json').write_text(json.dumps(pairs,indent=2)+'\n')
print('paired',len(rows),'dev',sum(r['split']=='dev' for r in rows),'matched',sum(r['matched'] for r in rows),'fit',params)
for split in ('dev','heldout'):
 for mbps,rtt in itertools.product((10,100,1000),(2,20,80)):
  a=[r for r in pairs if r['split']==split and r['mbps']==mbps and r['rtt']==rtt and r['matched']]
  ss=lambda k:sum(r[k] for r in a);full=ss('full')
  print(json.dumps(dict(split=split,mbps=mbps,rtt=rtt,n=len(a),always_inc=ss('inc')/full,wire_policy=ss('wire_policy')/full,fit_policy=ss('estimated_policy')/full,oracle_after=ss('oracle_after_index')/full,oracle_before=ss('oracle_before_index')/full,chosen_inc=sum(r['estimated_policy_inc'] for r in a),fit_win_vs_oracle_fraction=sum(abs(r['estimated_policy']-r['oracle_after_index'])<1e-9 for r in a)/len(a))))
