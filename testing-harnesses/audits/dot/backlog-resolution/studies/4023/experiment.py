import pathlib,sys,json,struct,math,contextlib,io,importlib.util
import pyarrow as pa,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('bound4022',base/'4022/experiment.py');x=importlib.util.module_from_spec(spec);spec.loader.exec_module(x);q=x.x;m=q.m

def one(f,k):return m.m.one(f,k,None)
def signed(v):return (v>>1)^-(v&1)
def sv(k,v):return m.vf(k,(v<<1)^(v>>63))
def add(v):
 z=sum(v);return z if -(1<<63)<=z<(1<<63) else None

def merge(raws):
 fs=[m.m.fields(raw)for raw in raws];counts=[one(f,1)for f in fs];nulls=[one(f,10)for f in fs];assert all(x is not None for x in counts)and all(x in (0,1)for x in nulls)
 out=m.vf(1,sum(counts));omitted=[];specific=set.union(*(set(f)-{1,10}for f in fs));assert len(specific)<=1
 if specific:
  k=next(iter(specific));parts=[m.m.fields(one(f,k))if k in f else {}for f in fs];nonempty=[p for p,n in zip(parts,counts)if n];z=b''
  if k in (2,4,3):
   # Missing exact bound from a nonempty source prevents that bound; an all-null side contributes none.
   for i,pick in ((1,min),(2,max)):
    vals=[one(p,i)for p in nonempty]
    if vals and all(v is not None for v in vals):
     if k==2:z+=sv(i,pick(signed(v)for v in vals))
     elif k==4:z+=m.bf(i,pick(vals))
     else:
      flo=[struct.unpack('<d',b)[0]for b in vals]
      if all(math.isfinite(v)for v in flo):
       target=pick(flo);ties={b for v,b in zip(flo,vals)if v==target}
       if len(ties)==1:z+=m.vi(i<<3|1)+next(iter(ties))
   if k in (2,4):
    vals=[one(p,3)for p in nonempty]
    if all(v is not None for v in vals):
     total=add(signed(v)for v in vals)
     if total is not None:z+=sv(3,total)
   else:omitted.append('float_sum')
  elif k==5:
   vectors=[q.packed(p,1)for p in parts];assert all(len(v)==1 for v in vectors);assert all(v[0]<=n for v,n in zip(vectors,counts));z=m.bf(1,m.vi(sum(v[0]for v in vectors)))
  elif k==8:
   vals=[one(p,1)for p in nonempty]
   if all(v is not None for v in vals):
    total=add(signed(v)for v in vals)
    if total is not None:z+=sv(1,total)
  else:omitted.append(f'kind_{k}')
  if z:out+=m.bf(k,z)
 out+=m.vf(10,int(any(nulls)));return out,omitted

def main(root):
 root=pathlib.Path(root);root.mkdir(exist_ok=True)
 with contextlib.redirect_stdout(io.StringIO()):x.main(root)
 result=[]
 for cohort in ('null-heavy','long-overflow'):
  for codec in ('uncompressed','zstd'):
   paths=[root/f'{cohort}-{codec}-{i}.orc'for i in range(3)];raws=[p.read_bytes()for p in paths[:2]];tails=[m.tail(r)for r in raws];a,b=tails;af,bf=a['fields'],b['fields'];assert af[4]==bf[4] and a['kind']==b['kind'] and a['block']==b['block']
   cols=[merge(pair)for pair in zip(af[7],bf[7])];body=bytearray(b'ORC');stripes=[];metas=[];hashes=[]
   for raw,info in zip(raws,tails):
    f=info['fields'];ms=m.m.fields(info['meta']);assert len(ms[1])==len(f[3])
    for si,st in zip(f[3],ms[1]):
     fields=m.m.fields(si);off=one(fields,1);ln=sum(m.m.one(fields,k,0)for k in (2,3,4));chunk=raw[off:off+ln];assert len(chunk)==ln
     stripes.append(m.vf(1,len(body))+b''.join(v for n,v in m.raws(si)if n!=1));body.extend(chunk);metas.append(m.bf(1,st));hashes.append(m.m.sha(chunk))
   delta=a['bodyEnd']-one(af,2);assert delta in(0,3)and b['bodyEnd']-one(bf,2)==delta
   footer=b''.join(v for n,v in m.raws(a['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,s)for s in stripes)+m.vf(6,one(af,6)+one(bf,6))+b''.join(m.bf(7,s)for s,_ in cols)
   meta=m.store_meta(b''.join(metas),a['kind'],a['block']);ft=m.store_meta(footer,a['kind'],a['block']);ps=b''.join(v for n,v in m.raws(a['ps'])if n not in(1,5))+m.vf(1,len(ft))+m.vf(5,len(meta));assert len(ps)<256
   assembled=bytes(body)+meta+ft+ps+bytes([len(ps)]);p=root/f'{cohort}-{codec}-merged.orc';p.write_bytes(assembled)
   source=pa.concat_tables([orc.ORCFile(v).read()for v in paths[:2]]);assert orc.ORCFile(p).read().equals(source)
   with p.open('rb')as fd:assert len(pyorc.Reader(fd))==len(source)
   oracle=m.tail(paths[2].read_bytes())['fields'];actual=m.tail(assembled)['fields'];checks=0
   for i,(g,w)in enumerate(zip(actual[7],oracle[7])):
    g,w=m.m.fields(g),m.m.fields(w)
    for k,v in g.items():
     if k in (1,10):assert v==w[k]
     else:
      u=m.m.fields(v[0]);z=m.m.fields(w[k][0]);assert all(z.get(n)==b for n,b in u.items()),(cohort,codec,i,k,u,z);checks+=len(u)
   result.append({'cohort':cohort,'codec':codec,'rows':len(source),'unchangedStripeBytes':len(body)-3,'newMetadataBytes':len(assembled)-len(body),'bytes':len(assembled),'sha':m.m.sha(assembled),'exactRetainedSpecificFields':checks,'omitted':[item for _,om in cols for item in om],'sourceSHA':[m.m.sha(raw)for raw in raws]})
 print(json.dumps({'cases':result},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(pathlib.Path(sys.argv[1]))
