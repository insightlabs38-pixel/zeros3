import pathlib,sys,json,importlib.util
import pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
def load(name,p):s=importlib.util.spec_from_file_location(name,p);m=importlib.util.module_from_spec(s);s.loader.exec_module(m);return m
a=load('source3999',base/'3999/experiment.py');m=load('merge4008',base/'4008/experiment.py')
def signed(v):return (v>>1)^-(v&1)
def zig(v):assert -(1<<63)<=v<(1<<63);return (v<<1)^(v>>63)
def val(f,n):return m.m.one(f,n,None)
def sv(n,v):return m.vf(n,zig(v))
def add(a,b):
 z=a+b;return z if -(1<<63)<=z<(1<<63) else None
def packed(f,id):
 out=[]
 for v in f.get(id,[]):
  if isinstance(v,int):out.append(v)
  else:
   p=0
   while p<len(v):q,p=m.m.varint(v,p);out.append(q)
 return out
def merge(a,b):
 x,y=m.m.fields(a),m.m.fields(b);nx,ny=val(x,1),val(y,1);hx,hy=val(x,10),val(y,10)
 assert nx is not None and ny is not None and hx in (0,1) and hy in (0,1)
 kinds=set(x)-{1,10};assert kinds==set(y)-{1,10}and len(kinds)<=1
 out=m.vf(1,nx+ny)+m.vf(10,int(hx or hy));omitted=[]
 if not kinds:return out,omitted
 k=next(iter(kinds));p,q=m.m.fields(val(x,k)),m.m.fields(val(y,k));z=b''
 if k==2:
  assert set(p)<= {1,2,3} and set(q)<= {1,2,3}
  if val(p,1)is not None and val(q,1)is not None:z+=sv(1,min(signed(val(p,1)),signed(val(q,1))))
  if val(p,2)is not None and val(q,2)is not None:z+=sv(2,max(signed(val(p,2)),signed(val(q,2))))
  if val(p,3)is not None and val(q,3)is not None:
   v=add(signed(val(p,3)),signed(val(q,3)))
   if v is not None:z+=sv(3,v)
 elif k==4:
  assert set(p)<= {1,2,3} and set(q)<= {1,2,3}
  if val(p,1)is not None and val(q,1)is not None:z+=m.bf(1,min(val(p,1),val(q,1)))
  if val(p,2)is not None and val(q,2)is not None:z+=m.bf(2,max(val(p,2),val(q,2)))
  if val(p,3)is not None and val(q,3)is not None:
   v=add(signed(val(p,3)),signed(val(q,3)))
   if v is not None:z+=sv(3,v)
 elif k==5:
  assert set(p)=={1}and set(q)=={1};u,v=packed(p,1),packed(q,1);assert len(u)==len(v)
  z=m.bf(1,b''.join(m.vi(a+b)for a,b in zip(u,v)))
 elif k==8:
  assert set(p)<={1}and set(q)<={1}
  if val(p,1)is not None and val(q,1)is not None:
   v=add(signed(val(p,1)),signed(val(q,1)))
   if v is not None:z+=sv(1,v)
 else:
  omitted.append(k);return out,omitted
 if z:out+=m.bf(k,z)
 return out,omitted
def main(root):
 root=pathlib.Path(root);root.mkdir(parents=True,exist_ok=True);t,source=a.table();parts=[t.slice(0,800),t.slice(800)]
 results=[]
 for codec in ('uncompressed','zstd'):
  raws=[];tails=[]
  for i,table in enumerate(parts):
   p=root/f'{codec}-{i}.orc';orc.write_table(table,p,stripe_size=131072,batch_size=512,compression=codec,row_index_stride=1024,dictionary_key_size_threshold=1.0)
   b=p.read_bytes();raws.append(b);tails.append(m.tail(b))
  x,y=tails;xf,yf=x['fields'],y['fields'];assert xf[4]==yf[4] and x['kind']==y['kind'] and x['block']==y['block'] and not xf.get(5)and not yf.get(5)
  assert [(n,v)for n,v in m.raws(x['footer'])if n not in(2,3,6,7)]==[(n,v)for n,v in m.raws(y['footer'])if n not in(2,3,6,7)]
  assert [(n,v)for n,v in m.raws(x['ps'])if n not in(1,5)]==[(n,v)for n,v in m.raws(y['ps'])if n not in(1,5)]
  assert len(xf[7])==len(yf[7]);cols=[merge(a,b)for a,b in zip(xf[7],yf[7])]
  body=bytearray(b'ORC');stripes=[];hashes=[];metas=[]
  for raw,info in zip(raws,tails):
   f=info['fields'];meta=m.m.fields(info['meta']);assert len(meta.get(1,[]))==len(f[3])
   for si,stat in zip(f[3],meta[1]):
    s=m.m.fields(si);off=val(s,1);ln=sum(m.m.one(s,i,0)for i in(2,3,4));assert not s.get(6) and not s.get(7)
    q=raw[off:off+ln];assert len(q)==ln
    stripes.append(m.vf(1,len(body))+b''.join(v for n,v in m.raws(si)if n!=1));body.extend(q);hashes.append(m.m.sha(q));metas.append(m.bf(1,stat))
  delta=x['bodyEnd']-val(xf,2);assert delta in(0,3)and y['bodyEnd']-val(yf,2)==delta
  footer=b''.join(v for n,v in m.raws(x['footer'])if n not in(2,3,6,7))+m.vf(2,len(body)-delta)+b''.join(m.bf(3,s)for s in stripes)+m.vf(6,val(xf,6)+val(yf,6))+b''.join(m.bf(7,s)for s,_ in cols)
  meta=m.store_meta(b''.join(metas),x['kind'],x['block']);ft=m.store_meta(footer,x['kind'],x['block']);ps=b''.join(v for n,v in m.raws(x['ps'])if n not in(1,5))+m.vf(1,len(ft))+m.vf(5,len(meta));assert len(ps)<256
  merged=bytes(body)+meta+ft+ps+bytes([len(ps)]);p=root/f'{codec}-merged.orc';p.write_bytes(merged)
  rr=orc.ORCFile(p);assert rr.read().equals(t)and rr.nstripes==len(hashes)
  with open(p,'rb')as fd:
   rr=pyorc.Reader(fd);assert len(rr)==len(t)and rr.num_of_stripes==len(hashes)
  got=m.tail(merged)['fields'];actual=[]
  for s in got[3]:
   d=m.m.fields(s);off=val(d,1);ln=sum(m.m.one(d,i,0)for i in (2,3,4));actual.append(m.m.sha(merged[off:off+ln]))
  assert actual==hashes
  # Full control produced only after merge, exact retained statistics comparison.
  oracle=root/f'{codec}-oracle.orc';orc.write_table(t,oracle,stripe_size=131072,batch_size=512,compression=codec,row_index_stride=1024,dictionary_key_size_threshold=1.0)
  of=m.tail(oracle.read_bytes())['fields'];assert len(of[7])==len(got[7])
  omitted=[];retained=0
  for i,(x,y)in enumerate(zip(got[7],of[7])):
   p,q=m.m.fields(x),m.m.fields(y)
   for k,v in p.items():
    if k in(1,10):assert v==q[k]
    else:
     assert k in q and m.m.fields(v[0])==m.m.fields(q[k][0]),(i,k,m.m.fields(v[0]),m.m.fields(q[k][0]));retained+=1
   omitted+=cols[i][1]
  results.append({'codec':codec,'rows':len(t),'sourceManifest':source,'sourceSHA':[m.m.sha(s)for s in raws],'mergedSHA':m.m.sha(merged),'oracleSHA':m.m.sha(oracle.read_bytes()),'unchangedStripeBytes':len(body)-3,'newMetadataBytes':len(meta)+len(ft)+len(ps)+1,'mergedBytes':len(merged),'oracleBytes':oracle.stat().st_size,'stripes':len(hashes),'stripeSHA':hashes,'retainedSpecificStats':retained,'omittedOptionalKinds':omitted})
 print(json.dumps({'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
