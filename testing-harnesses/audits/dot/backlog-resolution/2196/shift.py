"""Exact immutable encoded-piece references across actual Zarr shard layouts."""
import hashlib,json,pathlib,struct,itertools,math,time,os,shutil
import numpy as np,zarr
d=pathlib.Path(__file__).parent
source=pathlib.Path('/tmp/zs-resume/studies/2011/data')
rawsource=pathlib.Path('/tmp/zs-resume/studies/1937/data')
out=d/'data';out.mkdir(exist_ok=True)
U=(1<<64)-1
def sha(b):return hashlib.sha256(b).hexdigest()
def crc(b):
 n=0xffffffff
 for v in b:
  n^=v
  for _ in range(8):n=(n>>1)^(0x82f63b78 if n&1 else 0)
 return n^0xffffffff
def load(p):
 return {str(f.relative_to(p)):f.read_bytes() for f in p.rglob('*') if f.is_file()}
def pieces(fs):
 m=json.loads(fs['zarr.json']);o=m['chunk_grid']['configuration']['chunk_shape'];s=m['codecs'][0]['configuration'];i=s['chunk_shape'];ratio=[a//b for a,b in zip(o,i)]
 assert all(a%b==0 for a,b in zip(o,i)) and s['index_codecs']==[{'name':'bytes','configuration':{'endian':'little'}},{'name':'crc32c'}]
 n=math.prod(ratio);isz=16*n+4
 for name,b in fs.items():
  if name=='zarr.json':continue
  assert name.startswith('c/')
  sc=tuple(map(int,name.split('/')[1:]));start=s['index_location']=='start';at=0 if start else len(b)-isz
  assert at>=0
  idx=b[at:at+isz];assert crc(idx[:-4])==struct.unpack('<I',idx[-4:])[0]
  coords=itertools.product(*(range(x) for x in ratio))
  spans=[]
  for c,(off,ln) in zip(coords,struct.iter_unpack('<QQ',idx[:-4]),strict=True):
   if off==U and ln==U:continue
   assert ln>0 and off+ln<=len(b) and (off>=isz if start else off+ln<=at)
   cc=tuple(x*r+y for x,r,y in zip(sc,ratio,c));v=b[off:off+ln]
   spans.append((off,off+ln,cc,sha(v)))
  spans.sort();assert all(a[1]<=b[0] for a,b in zip(spans,spans[1:]))
  yield name,spans
def produce(label,array,inner,outer,loc,level):
 p=out/label
 zarr.create_array(store=str(p),data=array,chunks=inner,shards={'shape':outer,'index_location':loc},compressors=[zarr.codecs.ZstdCodec(level=level)],serializer=zarr.codecs.BytesCodec(endian='little'),fill_value=0,overwrite=True)
 assert np.asarray(zarr.open_array(str(p),mode='r')[:]).tobytes()==array.tobytes()
 return p
families=[('t5',source/'t5-zstd-base',(256,32),(1024,32),(2048,32),3),('weather',pathlib.Path('/tmp/zs-resume/studies/2146/plain'),(17,5,13),(68,10,26),(34,10,26),1)]
for family,p,inner,outerA,outerB,level in families:
 x=np.asarray(zarr.open_array(str(p),mode='r')[:]);k=inner[0]
 base=produce(family+'-old',x[:-k],inner,outerA,'end',level)
 target=produce(family+'-new',x[k:],inner,outerB,'start',level)
 old,new=load(base),load(target);bycoord={};byhash={}
 for f,spans in pieces(old):
  for lo,hi,c,h in spans:
   rec=(f,lo,hi-lo);bycoord[c]=(h,rec);byhash.setdefault(h,[]).append(rec)
 targetpieces=dict(pieces(new));y=np.asarray(zarr.open_array(str(target),mode='r')[:]).tobytes()
 for mode in ('coordinate','shift-aware','global-content'):
  plan={};whole=literal=reused=refs=0
  dst=out/('replay-'+family+'-'+mode)
  if dst.exists():shutil.rmtree(dst)
  dst.mkdir()
  for f,b in new.items():
   whole+=len(b);sel=[]
   if old.get(f)==b:sel=[(0,len(b),(f,0,len(b)))]
   else:
    for lo,hi,c,h in targetpieces.get(f,[]):
     key=(c[0]+1,*c[1:]) if mode=='shift-aware' else c
     same=bycoord.get(key);rec=same[1] if same and same[0]==h else None
     if mode=='global-content' and rec is None and h in byhash:rec=byhash[h][0]
     if rec:
      a,o,n=rec;assert n==hi-lo and old[a][o:o+n]==b[lo:hi];sel.append((lo,hi,rec))
   merged=[]
   for lo,hi,(a,o,n) in sel:
    if merged and merged[-1][1]==lo and merged[-1][2][0]==a and merged[-1][2][1]+merged[-1][2][2]==o:
     l,_,(f0,o0,n0)=merged[-1];merged[-1]=(l,hi,(f0,o0,n0+n))
    else:merged.append((lo,hi,(a,o,n)))
   arm=[];body=bytearray();at=0
   for lo,hi,(a,o,n) in merged:
    assert lo>=at
    if lo>at:body.extend(b[at:lo]);arm.append({'offset':at,'literal':lo-at});literal+=lo-at
    v=old[a][o:o+n];body.extend(v);arm.append({'offset':lo,'source':a,'source_offset':o,'length':n,'sha256':sha(v)});reused+=n;refs+=1;at=hi
   if at<len(b):body.extend(b[at:]);arm.append({'offset':at,'literal':len(b)-at});literal+=len(b)-at
   assert body==b
   plan[f]={'bytes':len(b),'sha256':sha(b),'ranges':arm}
   q=dst/f;q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(body)
  assert literal+reused==whole and load(dst)==new and np.asarray(zarr.open_array(str(dst),mode='r')[:]).tobytes()==y
  r={'family':family,'mode':mode,'whole':whole,'literal':literal,'reused':reused,'refs':refs,'plan_bytes':len(json.dumps(plan,separators=(',',':'))),'shift':k,'logical_sha256':sha(y),'old_logical_sha256':sha(x[:-k].tobytes()),'deleted':sorted(old.keys()-new.keys()),'files':plan}
  (d/(family+'-'+mode+'.json')).write_text(json.dumps(r,indent=1)+'\n');print({k:v for k,v in r.items()if k not in ('files','deleted')},flush=True);shutil.rmtree(dst)
