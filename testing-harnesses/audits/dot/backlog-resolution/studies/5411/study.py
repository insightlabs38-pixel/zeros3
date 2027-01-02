import gzip,json,pathlib,hashlib,statistics,collections,time
P=pathlib.Path(__file__).resolve().parents[2];ns={'__file__':str(P/'studies/5408/study.py')}
exec((P/'studies/5408/study.py').read_text().split('man=json.load')[0],ns)
fit,adaptive,pack,unpack,zc,zd=[ns[n] for n in ('fit','adaptive','pack','unpack','zc','zd')]
path=P/'studies/5409/out/offsets.json.gz';sha=hashlib.sha256(path.read_bytes()).hexdigest();assert sha==(P/'studies/5409/out/offsets.sha256').read_text().split()[0];data=json.load(gzip.open(path,'rt'));rows=[]
for r in data:
 v=r['Explicit'] or [];base=r['OffsetBytes']
 if not v:
  assert base==0
  continue
 assert all(0<=x<=65535 for x in v)
 start=time.perf_counter_ns();sizes={f'plain{k}':adaptive(v,g)for k,g in fit(v).items()}
 # Preserve native alignment information separately, including a length
 # for the low-bits stream and its exact reconstruction.
 q=[x>>2 for x in v];lo=[x&3 for x in v];lowraw=pack(lo,[2]*len(lo));lowz=zc.compress(bytes(lo));assert unpack(lowraw,[2]*len(lo))==lo and list(zd.decompress(lowz))==lo
 assert [(a<<2)|b for a,b in zip(q,lo)]==v
 for k,g in fit(q).items():
  n=adaptive(q,g);sizes[f'align{k}-raw']=n+len(lowraw)+5;sizes[f'align{k}-zstd']=n+len(lowz)+5
 dt=time.perf_counter_ns()-start
 best=min(sizes.values()) if sizes else base
 rows.append(dict(family=r['Family'],page=r['Page'],sha=r['PageSHA'],raw=r['Raw'],block=r['Block'],explicit=len(v),repeats=r['Repeats'],native=base,sizes=sizes,best=best,fit_ns=dt))
out=dict(trace_sha256=sha,results=rows)
(P/'studies/5411/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
for family in sorted({x['family']for x in rows}):
 q=[r for r in rows if r['family']==family];n=sum(x['native']for x in q);b=sum(x['block']for x in q);best=sum(min(x['native'],x['best'])for x in q);plain=sum(min(x['native'],min([v for k,v in x['sizes'].items()if k.startswith('plain')]or[x['native']]))for x in q);al=sum(min(x['native'],min([v for k,v in x['sizes'].items()if k.startswith('align')]or[x['native']]))for x in q)
 print(family,len(q),n,'plain',plain,'align',al,'combined',best,'block effect',round((n-best)/b*100,3),'wins',sum(x['best']<x['native']for x in q))
print('arms',len(rows),'native offset',sum(x['native']for x in rows),'oracle+fallback',sum(min(x['native'],x['best'])for x in rows),'native block',sum(x['block']for x in rows),'median fit ms',statistics.median(x['fit_ns']for x in rows)/1e6)
