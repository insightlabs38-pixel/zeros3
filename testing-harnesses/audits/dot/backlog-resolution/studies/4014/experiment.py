import pathlib,sys,json,importlib.util
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc,pyarrow.compute as pc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('merge4009',base/'4009/experiment.py');q=importlib.util.module_from_spec(spec);spec.loader.exec_module(q);m=q.m
def nullable(af,bf):
 out=[];counts=[];empty=0
 for i,(a,b)in enumerate(zip(af,bf)):
  x,y=m.m.fields(a),m.m.fields(b);assert set(x)<={1,3,10} and set(y)<={1,3,10}
  nx,ny=m.m.one(x,1),m.m.one(y,1);hx,hy=m.m.one(x,10),m.m.one(y,10);assert nx is not None and ny is not None and hx in(0,1)and hy in(0,1)
  stat=m.vf(1,nx+ny)+m.vf(10,int(hx or hy));counts.append(nx+ny)
  if i:
   bounds=[]
   for n,v in ((nx,x),(ny,y)):
    d=m.m.fields(m.m.one(v,3,b''));assert set(d)<={1,2,3}
    if n:
     low,high=m.m.one(d,1),m.m.one(d,2);assert low is not None and high is not None;q.finite64(low);q.finite64(high);bounds.append((low,high))
    else:
     assert 1 not in d and 2 not in d;empty+=1
   if bounds:
    low,high=bounds[0]
    if len(bounds)>1:low=q.pick(low,bounds[1][0],True);high=q.pick(high,bounds[1][1],False)
    stat+=m.bf(3,q.double_field(1,low)+q.double_field(2,high))
  out.append(m.bf(7,stat))
 return b''.join(out),counts,empty
def main(root):
 root=pathlib.Path(root);root.mkdir(parents=True,exist_ok=True)
 src=pq.read_table(base/'3947/out/observations-derived.parquet');mask=pc.is_null(src['AWND'])
 parts=[src.filter(mask).slice(0,8192),src.filter(pc.invert(mask)).slice(0,8192)]
 assert len(parts[0])==len(parts[1])==8192 and parts[0]['AWND'].null_count==8192 and parts[1]['AWND'].null_count==0
 t=pa.concat_tables(parts);out=[]
 for codec in ('uncompressed','zstd'):
  raws=[];tails=[]
  for i,p in enumerate(parts):
   f=root/f'{codec}-{i}.orc';orc.write_table(p,f,stripe_size=1048576,compression=codec,compression_block_size=65536,row_index_stride=4096)
   raw=f.read_bytes();raws.append(raw);tails.append(m.tail(raw))
  a,b=tails;af,bf=a['fields'],b['fields'];assert af[4]==bf[4] and a['kind']==b['kind']and a['block']==b['block']
  assert [(n,v)for n,v in m.raws(a['footer'])if n not in(2,3,6,7)]==[(n,v)for n,v in m.raws(b['footer'])if n not in(2,3,6,7)]
  rejected=False
  try:q.compose_stats(af[7],bf[7])
  except AssertionError:rejected=True
  assert rejected
  stats,counts,empty=nullable(af[7],bf[7]);assert empty>=2
  body=bytearray(b'ORC');stripes=[];hashes=[];metas=[]
  for raw,info in zip(raws,tails):
   ff=info['fields'];md=m.m.fields(info['meta']);assert len(ff[3])==len(md.get(1,[]))
   for si,st in zip(ff[3],md[1]):
    s=m.m.fields(si);off=m.m.one(s,1);n=sum(m.m.one(s,k,0)for k in(2,3,4));rawstripe=raw[off:off+n];assert len(rawstripe)==n
    stripes.append(m.vf(1,len(body))+b''.join(v for k,v in m.raws(si)if k!=1));body.extend(rawstripe);hashes.append(m.m.sha(rawstripe));metas.append(m.bf(1,st))
  delta=a['bodyEnd']-m.m.one(af,2);assert b['bodyEnd']-m.m.one(bf,2)==delta
  footer=b''.join(v for n,v in m.raws(a['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,s)for s in stripes)+m.vf(6,len(t))+stats
  md=m.store_meta(b''.join(metas),a['kind'],a['block']);ft=m.store_meta(footer,a['kind'],a['block']);ps=b''.join(v for n,v in m.raws(a['ps'])if n not in(1,5))+m.vf(1,len(ft))+m.vf(5,len(md));assert len(ps)<256
  merged=bytes(body)+md+ft+ps+bytes([len(ps)]);p=root/f'{codec}-merged.orc';p.write_bytes(merged)
  assert orc.ORCFile(p).read().equals(t)
  with open(p,'rb')as fd:rr=pyorc.Reader(fd);assert len(rr)==len(t)and rr.num_of_stripes==len(hashes)
  got=m.tail(merged)['fields'];oracle=root/f'{codec}-oracle.orc';orc.write_table(t,oracle,stripe_size=1048576,compression=codec,compression_block_size=65536,row_index_stride=4096)
  of=m.tail(oracle.read_bytes())['fields']
  for i,(x,y)in enumerate(zip(got[7],of[7])):
   x,y=m.m.fields(x),m.m.fields(y);assert m.m.one(x,1)==m.m.one(y,1)==counts[i] and m.m.one(x,10)==m.m.one(y,10)
   if 3 in x:
    dx,dy=m.m.fields(m.m.one(x,3)),m.m.fields(m.m.one(y,3));assert dx[1]==dy[1] and dx[2]==dy[2]
  out.append({'codec':codec,'rows':len(t),'actualEmptyStatSides':empty,'originalStrictReferenceRejected':rejected,'stripeBytesPreserved':len(body)-3,'metadataBytes':len(merged)-len(body),'mergedSHA':m.m.sha(merged),'counts':counts})
 print(json.dumps({'files':out},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
