import pathlib,sys,json,importlib.util,struct,math
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('merge4008',base/'4008/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def finite64(b):
 assert len(b)==8;v=struct.unpack('<d',b)[0];assert math.isfinite(v);return v
def pick(a,b,minimum):
 va,vb=finite64(a),finite64(b)
 if va==vb:assert a==b;return a
 return a if (va<vb if minimum else va>vb)else b
def double_field(k,b):return m.vi(k<<3|1)+b
def compose_stats(af,bf):
 assert len(af)==len(bf);out=[];counts=[]
 for i,(a,b)in enumerate(zip(af,bf)):
  x,y=m.m.fields(a),m.m.fields(b);assert set(x)<= {1,3,10} and set(y)<= {1,3,10}
  nx,ny=m.m.one(x,1),m.m.one(y,1);assert nx is not None and ny is not None
  hx,hy=m.m.one(x,10),m.m.one(y,10);assert hx in (0,1)and hy in (0,1)
  stat=m.vf(1,nx+ny)
  if i:
   dx,dy=m.m.fields(m.m.one(x,3)),m.m.fields(m.m.one(y,3));assert set(dx)=={1,2,3}and set(dy)=={1,2,3}
   low=pick(m.m.one(dx,1),m.m.one(dy,1),True);high=pick(m.m.one(dx,2),m.m.one(dy,2),False)
   stat+=m.bf(3,double_field(1,low)+double_field(2,high))
  else:assert 3 not in x and 3 not in y
  stat+=m.vf(10,int(bool(hx or hy)));out.append(m.bf(7,stat));counts.append(nx+ny)
 return b''.join(out),counts
def main(root):
 root=pathlib.Path(root);root.mkdir(parents=True,exist_ok=True)
 t=pq.read_table(base/'3947/out/observations-derived.parquet');parts=[t.slice(0,60000),t.slice(60000)]
 results=[]
 for codec in ('uncompressed','zstd'):
  raw=[];tails=[]
  for i,table in enumerate(parts):
   p=root/f'{codec}-{i}.orc';orc.write_table(table,p,stripe_size=1048576,compression=codec,compression_block_size=65536,row_index_stride=4096,batch_size=1024)
   q=p.read_bytes();raw.append(q);tails.append(m.tail(q))
  a,b=tails;af,bf=a['fields'],b['fields']
  assert a['kind']==b['kind'] and a['block']==b['block'] and af[4]==bf[4] and m.m.one(af,8)==m.m.one(bf,8)
  assert not af.get(5)and not bf.get(5)
  # Immutable static footer options must match exactly, no unknown source-specific fields silently changed.
  assert [(n,v)for n,v in m.raws(a['footer'])if n not in(2,3,6,7)]==[(n,v)for n,v in m.raws(b['footer'])if n not in(2,3,6,7)]
  assert [(n,v)for n,v in m.raws(a['ps'])if n not in(1,5)]==[(n,v)for n,v in m.raws(b['ps'])if n not in(1,5)]
  stats,counts=compose_stats(af[7],bf[7])
  body=bytearray(b'ORC');stripefields=[];stripehash=[];metaparts=[]
  for src,info in zip(raw,tails):
   f=info['fields'];meta=m.m.fields(info['meta']);assert len(meta.get(1,[]))==len(f[3])
   for si,st in zip(f[3],meta[1]):
    d=m.m.fields(si);off=m.m.one(d,1);ln=sum(m.m.one(d,k,0)for k in(2,3,4));assert not d.get(6)and not d.get(7)
    data=src[off:off+ln];assert len(data)==ln;stripefields.append(m.vf(1,len(body))+b''.join(v for n,v in m.raws(si)if n!=1));body.extend(data);stripehash.append(m.m.sha(data));metaparts.append(m.bf(1,st))
  delta=a['bodyEnd']-m.m.one(af,2);assert delta in (0,3)and b['bodyEnd']-m.m.one(bf,2)==delta
  footer=b''.join(v for n,v in m.raws(a['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,v)for v in stripefields)+m.vf(6,sum(m.m.one(x['fields'],6)for x in tails))+stats
  meta=m.store_meta(b''.join(metaparts),a['kind'],a['block']);ft=m.store_meta(footer,a['kind'],a['block']);ps=b''.join(v for n,v in m.raws(a['ps'])if n not in(1,5))+m.vf(1,len(ft))+m.vf(5,len(meta));assert len(ps)<256
  merged=bytes(body)+meta+ft+ps+bytes([len(ps)]);p=root/f'{codec}-merged.orc';p.write_bytes(merged)
  rr=orc.ORCFile(p);assert rr.read().equals(t)and rr.nstripes==len(stripehash)
  with open(p,'rb')as fd:
   rr=pyorc.Reader(fd);assert len(rr)==len(t) and rr.num_of_stripes==len(stripehash)
  got=m.tail(merged)['fields'];actual=[]
  for si in got[3]:
   d=m.m.fields(si);off=m.m.one(d,1);ln=sum(m.m.one(d,k,0)for k in(2,3,4));actual.append(m.m.sha(merged[off:off+ln]))
  assert actual==stripehash
  # Independent full producer only after assembled result exists, never used to build it.
  oracle=root/f'{codec}-oracle.orc';orc.write_table(t,oracle,stripe_size=1048576,compression=codec,compression_block_size=65536,row_index_stride=4096,batch_size=1024)
  of=m.tail(oracle.read_bytes())['fields'];assert len(of[7])==len(got[7])
  for i,(x,y)in enumerate(zip(got[7],of[7])):
   x,y=m.m.fields(x),m.m.fields(y)
   assert m.m.one(x,1)==m.m.one(y,1)==counts[i] and m.m.one(x,10)==m.m.one(y,10)
   if i:
    dx,dy=m.m.fields(m.m.one(x,3)),m.m.fields(m.m.one(y,3));assert set(dx)=={1,2}
    assert dx[1]==dy[1] and dx[2]==dy[2]
  results.append({'codec':codec,'rows':len(t),'sourceSHA':[m.m.sha(v)for v in raw],'mergedSHA':m.m.sha(merged),'oracleSHA':m.m.sha(oracle.read_bytes()),'stripeCount':len(stripehash),'unchangedStripeBytes':len(body)-3,'newMetadataBytes':len(meta)+len(ft)+len(ps)+1,'mergedBytes':len(merged),'oracleBytes':oracle.stat().st_size,'retainedStatsColumns':len(counts),'omittedFloatSums':len(counts)-1,'stripeSHA':stripehash})
 print(json.dumps({'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
