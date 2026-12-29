import pathlib,sys,json,hashlib,importlib.util
import pyarrow as pa,pyarrow.parquet as pq,pyarrow.orc as orc,pyorc
base=pathlib.Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('orc3996',base/'3996/experiment.py');m=importlib.util.module_from_spec(spec);spec.loader.exec_module(m)
def vi(v):
 assert v>=0;b=bytearray()
 while v>=128:b.append((v&127)|128);v>>=7
 b.append(v);return bytes(b)
def vf(n,v):return vi(n<<3)+vi(v)
def bf(n,b):return vi(n<<3|2)+vi(len(b))+b
def raws(b):
 p=0;out=[]
 while p<len(b):
  a=p;k,p=m.varint(b,p);n,w=k>>3,k&7;assert n
  if w==0:_,p=m.varint(b,p)
  elif w in (1,5):p+=8 if w==1 else 4
  elif w==2:l,p=m.varint(b,p);p+=l
  else:raise ValueError('wire')
  assert p<=len(b);out.append((n,b[a:p]))
 return out
def tail(b):
 assert b[:3]==b'ORC';pss=len(b)-1-b[-1];ps=b[pss:-1];p=m.fields(ps);kind=m.one(p,2,0);bs=m.one(p,3,256<<10);fl=m.one(p,1);ml=m.one(p,5,0);fs=pss-fl;ms=fs-ml
 footer=m.decode(b[fs:pss],kind,bs)[0];meta=m.decode(b[ms:fs],kind,bs)[0];f=m.fields(footer)
 assert not f.get(10) and not m.one(f,11,0)
 return {'kind':kind,'block':bs,'ps':ps,'footer':footer,'meta':meta,'fields':f,'bodyEnd':ms,'psStart':pss}
def store_meta(raw,kind,block):
 if kind==0:return raw
 return b''.join((len(raw[i:i+block])*2+1).to_bytes(3,'little')+raw[i:i+block]for i in range(0,len(raw),block))
def main(out):
 root=pathlib.Path(out);root.mkdir(parents=True,exist_ok=True)
 t=pq.read_table(base/'3947/out/observations-derived.parquet');parts=[t.slice(0,60000),t.slice(60000)]
 results=[]
 for codec in ('uncompressed','zstd'):
  raw=[];tails=[]
  for i,table in enumerate(parts+[t]):
   p=root/f'{codec}-{i}.orc';orc.write_table(table,p,stripe_size=1048576,compression=codec,compression_block_size=65536,row_index_stride=4096,batch_size=1024)
   b=p.read_bytes();raw.append(b);tails.append(tail(b));assert orc.ORCFile(p).read().equals(table)
  a,b,oracle=tails;assert a['kind']==b['kind']==oracle['kind'] and a['block']==b['block']==oracle['block']
  af,bf0,of=a['fields'],b['fields'],oracle['fields']
  assert af[4]==bf0[4]==of[4] and m.one(af,8)==m.one(bf0,8)==m.one(of,8)
  # The oracle is used solely for complete file-level column stats and footer template.
  assert not af.get(5) and not bf0.get(5) and not of.get(5)
  body=bytearray(b'ORC');stripe_fields=[];stripe_sha=[];meta_parts=[]
  for src,info in zip(raw[:2],tails[:2]):
   ff=info['fields'];meta=m.fields(info['meta'])
   assert len(meta.get(1,[]))==len(ff[3])
   for si,stat in zip(ff[3],meta[1]):
    s=m.fields(si);off=m.one(s,1);il=m.one(s,2,0);dl=m.one(s,3,0);fl=m.one(s,4);nr=m.one(s,5,0)
    assert not s.get(6) and not s.get(7)
    data=src[off:off+il+dl+fl];assert len(data)==il+dl+fl
    stripe_fields.append(vf(1,len(body))+b''.join(v for n,v in raws(si)if n!=1));stripe_sha.append(m.sha(data));body.extend(data);meta_parts.append(bf(1,stat))
  # Actual producer contentLength convention, not a guessed constant.
  oracle_content=m.one(of,2);delta=oracle['bodyEnd']-oracle_content;assert delta in (0,3)
  assert all(info['bodyEnd']-m.one(info['fields'],2)==delta for info in tails)
  footer=b''.join(v for n,v in raws(oracle['footer'])if n not in (2,3,6))
  footer+=vf(2,len(body)-delta)+b''.join(bf(3,s)for s in stripe_fields)+vf(6,len(t))
  meta=b''.join(meta_parts);storedMeta=store_meta(meta,a['kind'],a['block']);storedFooter=store_meta(footer,a['kind'],a['block'])
  # Keep exact compatible postscript options, replace only encoded lengths.
  ps=b''.join(v for n,v in raws(oracle['ps'])if n not in (1,5))+vf(1,len(storedFooter))+vf(5,len(storedMeta))
  assert len(ps)<256
  merged=bytes(body)+storedMeta+storedFooter+ps+bytes([len(ps)]);p=root/f'{codec}-merged.orc';p.write_bytes(merged)
  reader=orc.ORCFile(p);assert reader.read().equals(t) and reader.nstripes==len(stripe_sha)
  ff=tail(merged)['fields'];actual=[]
  for si in ff[3]:
   s=m.fields(si);off=m.one(s,1);n=sum(m.one(s,i,0)for i in (2,3,4));actual.append(m.sha(merged[off:off+n]))
  assert actual==stripe_sha
  with open(p,'rb')as fd:
   rr=pyorc.Reader(fd);assert len(rr)==len(t) and rr.num_of_stripes==len(stripe_sha)
  results.append({'codec':codec,'sourceFiles':[m.sha(v)for v in raw[:2]],'oracleSHA':m.sha(raw[2]),'mergedSHA':m.sha(merged),'sourceStripes':len(stripe_sha),'unchangedStripeBytes':len(body)-3,'newMetadataBytes':len(storedMeta)+len(storedFooter)+len(ps)+1,'mergedBytes':len(merged),'oracleBytes':len(raw[2]),'rows':len(t),'stripeSHA':stripe_sha,'oracleStatsBytes':sum(len(v)for v in of.get(7,[]))})
 print(json.dumps({'files':results},sort_keys=True,separators=(',',':')))
if __name__=='__main__':main(sys.argv[1])
