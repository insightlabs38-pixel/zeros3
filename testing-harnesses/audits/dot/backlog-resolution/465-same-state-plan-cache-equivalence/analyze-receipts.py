from pathlib import Path
import json,sys,collections
p=Path(sys.argv[1])
def load(f):return json.loads(f.read_text())
def norm_report(r):return {k:r.get(k) for k in ['current','planned','options','changes']}
def dg(a,b,path=''):
 if type(a)!=type(b):yield path,a,b;return
 if isinstance(a,dict):
  for k in sorted(a.keys()|b.keys()):
   if k not in a or k not in b:yield path+'/'+k,a.get(k),b.get(k)
   else:yield from dg(a[k],b[k],path+'/'+k)
 elif isinstance(a,list):
  if len(a)!=len(b):yield path+'/length',len(a),len(b)
  for i,(x,y) in enumerate(zip(a,b)):yield from dg(x,y,path+'/'+str(i))
 elif a!=b:yield path,a,b
def report_family(f,e):
 base=f'{f}-{e:02d}'
 fs=[p/f'{base}-dry{j}.json' for j in range(4)]
 if not all(f.is_file() for f in fs):
  print(base,'incomplete; do not infer equality')
  return False
 r=[load(f) for f in fs]
 results=[]
 for i,j in [(0,3),(1,2),(0,1),(0,2)]:
  a,b=norm_report(r[i]),norm_report(r[j]);delta=list(dg(a,b))
  print(base,i,j,'exact' if not delta else f'DIFF {len(delta)}')
  for k,x,y in delta[:20]:print(' ',k,repr(x)[:160],repr(y)[:160])
  results.append(not delta)
 # JSON includes all fields; preserve informational differences separately.
 for j,x in enumerate(r):
  print(' metrics',j,'encodes',x.get('encodes'),'work',x.get('work_bytes'),'reuse',x.get('reuse'),'planned',x.get('planned',{}).get('bytes'))
 # Diagnostic-only full candidate comparison; do not conflate late diagnostic state with original dry arm.
 gfiles=[p/f'{base}-graph-nocache{x}.json' for x in ('true','false')]
 if all(x.is_file() for x in gfiles):
  gg=[load(x) for x in gfiles]
  def keys(r):return (r['Target'],r['Label'],r['Option'],r['Bases'])
  g=[collections.defaultdict(list) for _ in range(2)]
  for i,rows in enumerate(gg):
   for row in rows:g[i][keys(row)].append(row)
  ka,kb=set(g[0]),set(g[1]);print(' graph key sets',len(ka),len(kb),'only',len(ka-kb),len(kb-ka),'duplicates',sum(len(v)-1 for v in g[0].values()),sum(len(v)-1 for v in g[1].values()))
  diffs=collections.Counter()
  examples=[]
  for k in sorted(ka&kb):
   a,b=g[0][k],g[1][k]
   if len(a)>1 or len(b)>1:
    a=sorted(a,key=lambda r:json.dumps(r,sort_keys=True));b=sorted(b,key=lambda r:json.dumps(r,sort_keys=True))
   if len(a)!=len(b):diffs['multiplicity']+=1
   for x,y in zip(a,b):
    for fld in ['Pieces','Layout','N','Phys','Write','Meta']:
     if x[fld]!=y[fld]:
      diffs[fld]+=1
      if len(examples)<15:examples.append((k,fld,x[fld],y[fld]))
  print(' graph common changes',diffs)
  for ex in examples:print(' ',ex)
 return all(results)
allgood=True
for f,n in [('Go',5),('DEX',6)]:
 for e in range(n):allgood=report_family(f,e) and allgood
print('JSON comparison complete/all exact:',allgood)
