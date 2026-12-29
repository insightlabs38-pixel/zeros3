"""Bounded shared payload frames on the two actual Go source profiles of 3572."""
import hashlib,json,os,pathlib,random,statistics,struct,sys,tempfile,zstandard as zstd
from collections import Counter
base=pathlib.Path(sys.argv[1]); prior=json.load(open(pathlib.Path(__file__).parent.parent/'3572/out/result.json'))
roots=[pathlib.Path(p) for p in prior['sources'].values()]
objects={};manifest_count=0;logical=0
def walk(p):
 if p.is_symlink():return
 if p.is_dir():
  for q in sorted(p.iterdir(),key=lambda q:os.fsencode(q.name)):yield from walk(q)
 elif p.is_file():yield p
def hashfile(p):
 with p.open('rb') as f:return hashlib.file_digest(f,'sha256').digest()
for root in roots:
 for p in walk(root):
  n=p.stat().st_size; h=hashfile(p); key=(h,n); manifest_count+=1;logical+=n
  objects.setdefault(key,(p,os.fsencode(p.relative_to(root))))
assert len(objects)==prior['unique_objects'] and logical==sum(r['logical'] for r in prior['baseline'].values())
assert sum(k[1] for k in objects)==prior['unique_payload']
c=zstd.ZstdCompressor(level=3,write_checksum=True); dc=zstd.ZstdDecompressor()
keys=sorted(objects);positive=[k for k in keys if k[1]]; rng=random.Random(3574)
qs=[]
for k in rng.sample(positive,256):
 n=k[1];l=min(4096,n);qs.append((k,rng.randrange(n-l+1),l))
for k in sorted(positive,key=lambda k:(-k[1],k[0]))[:24]:
 n=k[1]; l=min(4096,n)
 for o in sorted(set([0,max(0,n//2-17),max(0,n-l)])):qs.append((k,o,l))
def p95(xs):return sorted(xs)[(len(xs)*95+99)//100-1]

def variant(tiers,inline_cut):
 sortedpaths=sorted(objects,key=lambda k:(objects[k][1],k));frames=[];directory={};inline=bytearray()
 with tempfile.TemporaryFile(dir=base) as fd:
  for k in sortedpaths:
   if k[1]<=inline_cut:
    b=objects[k][0].read_bytes();assert hashlib.sha256(b).digest()==k[0];directory[k]=(-1,len(inline));inline+=b
  for t,(max_size,step) in enumerate(tiers):
   selected=[k for k in sortedpaths if k not in directory and k[1]<=max_size]
   fbase=len(frames); stage=bytearray();total=0
   def flush():
    if not stage:return
    raw=bytes(stage);packed=c.compress(raw);pos=fd.tell();fd.write(packed);frames.append((pos,len(packed),len(raw),hashlib.sha256(raw).digest(),hashlib.sha256(packed).digest()));stage.clear()
   for k in selected:
    directory[k]=(t,total);digest=hashlib.sha256()
    with objects[k][0].open('rb') as f:
     while b:=f.read(step-len(stage)):
      stage.extend(b);total+=len(b);digest.update(b)
      if len(stage)==step:flush()
    assert digest.digest()==k[0]
   flush();tier_data.append((fbase,len(frames),step,total))
  assert len(directory)==len(objects)
  body_size=fd.tell()
  def frame(i):
   pos,cl,rl,rh,wh=frames[i];fd.seek(pos);packed=fd.read(cl);assert hashlib.sha256(packed).digest()==wh;raw=dc.decompress(packed,max_output_size=rl);assert len(raw)==rl and hashlib.sha256(raw).digest()==rh;return raw,cl
  last=-1;cached=b''
  for k,(t,pos) in sorted(directory.items(),key=lambda x:x[1]):
   h,n=k;d=hashlib.sha256();remain=n
   if t<0:d.update(inline[pos:pos+n])
   else:
    fb,fe,step,allbytes=tier_data[t];assert pos+n<=allbytes
    while remain:
     i,within=divmod(pos,step);i+=fb;assert i<fe
     if last!=i:cached,_=frame(i);last=i
     take=min(remain,len(cached)-within);assert take>0;d.update(cached[within:within+take]);pos+=take;remain-=take
   assert d.digest()==h
  counts=Counter(int.from_bytes(k[0][:2],'big')>>4 for k in keys);starts=[0]*4097
  for i in range(4096):starts[i+1]=starts[i]+counts[i]
  ratios=[];wire=dec=ret=read=0
  for k,off,n in qs:
   pre=int.from_bytes(k[0][:2],'big')>>4;lo,hi=starts[pre:pre+2];dirbytes=8
   while lo<hi:
    ix=(lo+hi)//2;dirbytes+=56
    if keys[ix]==k:break
    if keys[ix]<k:lo=ix+1
    else:hi=ix
   assert keys[ix]==k
   t,pos=directory[k];pos+=off;span=0;body=0;dbytes=0;parts=[]
   if t<0:parts.append(inline[pos:pos+n]);body=n
   else:
    fb,fe,step,allbytes=tier_data[t];remain=n;dirbytes+=32
    while remain:
     idx,within=divmod(pos,step);idx+=fb;assert idx<fe;raw,cl=frame(idx);take=min(remain,len(raw)-within);parts.append(raw[within:within+take]);remain-=take;pos+=take;span+=80;body+=cl;dbytes+=len(raw)
   with objects[k][0].open('rb')as f:f.seek(off);assert f.read(n)==b''.join(parts)
   total=dirbytes+span+body;ratios.append(total/n);wire+=body;dec+=dbytes;ret+=n;read+=total
  overhead=len(keys)*56+4097*4+len(frames)*80+len(inline)+len(tiers)*32+prior['metadata']['compressed']
  return dict(tiers=tiers,inline_threshold=inline_cut,frames=len(frames),body=body_size,inline_bytes=len(inline),full_storage=body_size+overhead,queries=len(qs),returned=ret,requested=read,body_read=wire,decoded=dec,median_amp=statistics.median(ratios),p95_amp=p95(ratios))
rows=[]
for tiers,cut in [([(4096,4096),(2**63,65536)],64), ([(4096,4096),(65536,16384),(2**63,65536)],64), ([(4096,4096),(65536,16384),(2**63,262144)],64), ([(4096,4096),(65536,16384),(2**63,65536)],256), ([(4096,4096),(65536,16384),(2**63,65536)],1024), ([(4096,2048),(65536,8192),(2**63,65536)],256)]:
 tier_data=[];x=variant(tiers,cut);rows.append(x);print(json.dumps(x),flush=True)
print(json.dumps(dict(version=zstd.__version__,objects=len(objects),rows=rows)))
