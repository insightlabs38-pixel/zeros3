import pathlib,sys,json,importlib.util
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc,pyorc,zstandard
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('source4009',base/'4009/experiment.py');q=importlib.util.module_from_spec(spec);spec.loader.exec_module(q);m=q.m
def main(root):
 root=pathlib.Path(root);root.mkdir(parents=True,exist_ok=True)
 t=pq.read_table(base/'3947/out/observations-derived.parquet');parts=[t.slice(0,60000),t.slice(60000)]
 out=[]
 for codec in ('zlib','zstd'):
  raws=[];tails=[]
  for i,(table,block,target)in enumerate(zip(parts,(65536,131072),(262144,1048576))):
   p=root/f'{codec}-{i}.orc';orc.write_table(table,p,stripe_size=target,compression=codec,compression_block_size=block,row_index_stride=4096,batch_size=1024)
   b=p.read_bytes();raws.append(b);tails.append(m.tail(b));assert tails[-1]['block']==block
  a,b=tails;af,bf=a['fields'],b['fields'];assert a['kind']==b['kind'] and af[4]==bf[4] and m.m.one(af,8)==m.m.one(bf,8)
  assert [(n,v)for n,v in m.raws(a['footer'])if n not in(2,3,6,7)]==[(n,v)for n,v in m.raws(b['footer'])if n not in(2,3,6,7)]
  assert [(n,v)for n,v in m.raws(a['ps'])if n not in(1,3,5)]==[(n,v)for n,v in m.raws(b['ps'])if n not in(1,3,5)]
  stats,counts=q.compose_stats(af[7],bf[7]);block=max(a['block'],b['block'])
  body=bytearray(b'ORC');stripeFields=[];hashes=[];metas=[]
  for raw,info in zip(raws,tails):
   f=info['fields'];md=m.m.fields(info['meta']);assert len(md.get(1,[]))==len(f[3])
   for si,st in zip(f[3],md[1]):
    s=m.m.fields(si);off=m.m.one(s,1);length=sum(m.m.one(s,k,0)for k in(2,3,4));data=raw[off:off+length];assert len(data)==length
    stripeFields.append(m.vf(1,len(body))+b''.join(v for n,v in m.raws(si)if n!=1));body.extend(data);hashes.append(m.m.sha(data));metas.append(m.bf(1,st))
  delta=a['bodyEnd']-m.m.one(af,2);assert b['bodyEnd']-m.m.one(bf,2)==delta
  footer=b''.join(v for n,v in m.raws(a['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,s)for s in stripeFields)+m.vf(6,len(t))+stats
  meta=m.store_meta(b''.join(metas),a['kind'],block);ft=m.store_meta(footer,a['kind'],block)
  def assemble(maxblock):
   ps=b''.join(v for n,v in m.raws(a['ps'])if n not in(1,3,5))+m.vf(1,len(ft))+m.vf(3,maxblock)+m.vf(5,len(meta));assert len(ps)<256
   return bytes(body)+meta+ft+ps+bytes([len(ps)])
  merged=assemble(block);p=root/f'{codec}-merged.orc';p.write_bytes(merged)
  rr=orc.ORCFile(p);assert rr.read().equals(t) and rr.nstripes==len(hashes)
  with open(p,'rb')as f:
   rr=pyorc.Reader(f);assert len(rr)==len(t)and rr.num_of_stripes==len(hashes)
  # Decode all physical streams using larger declared block, independent source bit comparison.
  m.m.inspect(p,t)
  got=m.tail(merged)['fields'];actual=[]
  for si in got[3]:
   s=m.m.fields(si);off=m.m.one(s,1);ln=sum(m.m.one(s,k,0)for k in(2,3,4));actual.append(m.m.sha(merged[off:off+ln]))
  assert actual==hashes
  # Negative control: smaller declaration is not sufficient for larger compressed chunks.
  low=root/f'{codec}-wrong-small.orc';low.write_bytes(assemble(min(a['block'],b['block'])))
  failed=False
  try:m.m.inspect(low,t)
  except (AssertionError,ValueError,OSError,pa.ArrowException,zstandard.ZstdError) as e:failed=True;failure=type(e).__name__
  assert failed
  out.append({'codec':codec,'sourceBlocks':[a['block'],b['block']],'mergedBlock':block,'stripes':len(hashes),'unchangedStripeBytes':len(body)-3,'mergedBytes':len(merged),'newMetadataBytes':len(merged)-len(body),'mergedSHA':m.m.sha(merged),'smallerBlockRejected':failed,'failureType':failure})
 print(json.dumps({'files':out},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
