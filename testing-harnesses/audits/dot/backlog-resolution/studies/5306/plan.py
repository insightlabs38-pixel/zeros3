import pathlib,hashlib,json
base=pathlib.Path(__file__).resolve().parents[1];out=base/'5306/out';src=pathlib.Path('/tmp/zs-cdf5306')
# Reuse only parser definitions from the separately verified independent 5292 reference.
ns={'__file__':str(base/'5292/reference.py')}
code=(base/'5292/reference.py').read_text().split('def compare_attrs(',1)[0]
exec(compile(code,str(base/'5292/reference.py'),'exec'),ns);Header=ns['Header']
def sha(b):return hashlib.sha256(b).hexdigest()
results=[]
for ver in range(1,4):
 op=src/f'v{ver-1}.nc';np=src/f'v{ver}.nc';a=op.read_bytes();b=np.read_bytes();old=Header(op);new=Header(np);spans=[]
 def named(x,y,n):
  if n and a[x:x+n]==b[y:y+n] and len(a[x:x+n])==n:spans.append((y,x,n))
 if old.header==new.header:named(0,0,new.header) # whole unchanged header only
 om={v['name']:v for v in old.vars}
 for v in new.vars:
  w=om.get(v['name'])
  if w is None or v['record'] or w['record'] or v['type']!=w['type'] or v['shape']!=w['shape']:continue
  named(w['begin'],v['begin'],v['raw'])
 ov=[v for v in old.vars if v['record']];nv=[v for v in new.vars if v['record']]
 assert [(v['name'],v['type'],v['raw']) for v in ov]==[(v['name'],v['type'],v['raw']) for v in nv]
 assert old.record_stride==new.record_stride
 ob=min(v['begin'] for v in ov);nb=min(v['begin'] for v in nv);stride=old.record_stride
 for i in range(min(old.records,new.records)):
  named(ob+i*stride,nb+i*stride,min(stride,len(a)-(ob+i*stride),len(b)-(nb+i*stride)))
 spans.sort();merged=[]
 for y,x,n in spans:
  if merged and merged[-1][0]+merged[-1][2]==y and merged[-1][1]+merged[-1][2]==x:
   q=merged[-1];merged[-1]=(q[0],q[1],q[2]+n)
  else:merged.append((y,x,n))
 def pieces(ss):
  pos=0;rows=[]
  for y,x,n in ss:
   assert y>=pos
   if y>pos:rows.append({'kind':'literal','target':pos,'length':y-pos})
   rows.append({'kind':'named','target':y,'source':x,'length':n});pos=y+n
  if pos<len(b):rows.append({'kind':'literal','target':pos,'length':len(b)-pos})
  return rows
 def replay(rows):
  return b''.join(a[r['source']:r['source']+r['length']] if r['kind']=='named' else b[r['target']:r['target']+r['length']] for r in rows)
 raw=pieces(spans);fused=pieces(merged);assert replay(raw)==b==replay(fused)
 r={'label':f'v{ver-1}-v{ver}','old':op.name,'target':np.name,'old_sha':sha(a),'target_sha':sha(b),'old_length':len(a),'target_length':len(b),'old_records':old.records,'new_records':new.records,'old_record_begin':ob,'new_record_begin':nb,'stride':stride,'old_header':old.header,'new_header':new.header,'named_bytes':sum(x[2] for x in merged),'literal_bytes':sum(x['length'] for x in fused if x['kind']=='literal'),'unmerged':raw,'merged':fused}
 results.append(r);old.close();new.close()
(out/'plan.json').write_text(json.dumps(results,indent=2)+'\n')
for r in results:print({k:v for k,v in r.items() if k not in ['unmerged','merged']},'pieces',len(r['unmerged']),len(r['merged']))
