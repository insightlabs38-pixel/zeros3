import calendar,collections,hashlib,json,pathlib,time
import numpy as np,pyarrow.parquet as pq,openzl.ext as zl
P=pathlib.Path(__file__).resolve().parents[2];man=json.load(open(P/'studies/5383/out/manifest.json'));raw=pathlib.Path('/tmp/zs-frontier5383/pages.bin').read_bytes();assert hashlib.sha256(raw).hexdigest()==man['payload_sha']
class ZL:
 def __init__(self,name,level):
  self.c=zl.Compressor();self.c.set_parameter(zl.CParam.FormatVersion,zl.MAX_FORMAT_VERSION);self.c.set_parameter(zl.CParam.CompressionLevel,level);self.c.set_parameter(zl.CParam.ContentChecksum,1);self.c.set_parameter(zl.CParam.CompressedChecksum,1);self.c.select_starting_graph(getattr(zl.graphs,name)()(self.c))
 def run(self,a):
  cc=zl.CCtx();cc.ref_compressor(self.c);b=cc.compress([zl.Input(zl.Type.Numeric,a)]);out=zl.DCtx().decompress(b);assert len(out)==1 and out[0].type==zl.Type.Numeric;return b,out[0].content.as_bytes()
codecs={n:ZL(g,l) for n,g,l in [('numeric6','Compress',6),('numeric7','Compress',7),('fieldlz','FieldLz',6),('entropy','Entropy',6)]}
def diff(a,l):
 o=a.copy()
 if l<len(a):o[l:]=a[l:]-a[:-l]
 return o
def undiff(r,l):
 a=r.copy()
 for k in range(min(l,len(a))):a[k::l]=np.cumsum(r[k::l],dtype=r.dtype)
 return a
def transform(a,ls,zig):
 for l in ls:a=diff(a,l)
 if zig:
  s=a.view(np.dtype('<i'+str(a.dtype.itemsize)));a=(a<<1)^((s>>(a.dtype.itemsize*8-1)).view(a.dtype))
 return a
def restore(a,ls,zig):
 if zig:a=(a>>1)^(-(a&1))
 for l in ls[::-1]:a=undiff(a,l)
 return a
sources=[];pages=[]
for p in man['rows']:
 b=raw[p['offset']:p['offset']+p['size']];assert hashlib.sha256(b).hexdigest()==p['sha256'];pages.append((p['family'],str(p['page']),np.frombuffer(b,np.dtype('<u'+str(p['width'])))))
# Distinct actual station observations, selected documented elements, source
# quality flags verified; no generated values introduced, absent days omitted.
gh=json.load(open(P/'studies/5399/out/reference.json'))['sources']
for s in gh:
 path=pathlib.Path('/tmp/zs-ghcn5399')/(s['station']+'.dly');b=path.read_bytes();assert hashlib.sha256(b).hexdigest()==s['sha256'];sources.append(s);vals=collections.defaultdict(list)
 for line in b.splitlines():
  el=line[17:21].decode();y=int(line[11:15]);m=int(line[15:17])
  if y>2025 or el not in ('TMAX','TMIN','PRCP','SNOW','AWND'):continue
  for day in range(calendar.monthrange(y,m)[1]):
   at=21+8*day;x=int(line[at:at+5])
   if x!=-9999 and line[at+6:at+7]==b' ' and -32768<=x<=32767:vals[el].append(x)
 for el,values in vals.items():
  a=np.asarray(values,dtype='<i2').view('<u2');n=16384
  for j in range(0,len(a),n):
   if len(a[j:j+n])>=1024:pages.append(('ghcn-'+el,s['station']+':'+str(j),a[j:j+n]))
# Real nonnull float64 TLC chunks from separate columns; do not replace nulls.
tlc=json.load(open(P/'studies/5398/out/reference.json'))['sources'][0];path=pathlib.Path('/tmp/zs-tlc5398')/tlc['name'];assert hashlib.sha256(path.read_bytes()).hexdigest()==tlc['sha256'];sources.append(tlc)
q=pq.ParquetFile(path)
for name in ('fare_amount','tip_amount','trip_distance'):
 seen=0
 for b in q.iter_batches(batch_size=8192,columns=[name]):
  x=b.column(0)
  if x.null_count==0 and seen%37==0:
   a=np.ascontiguousarray(x.to_numpy(),dtype='<f8').view('<u8');pages.append(('tlc-'+name,str(seen),a))
  seen+=1
results=[];refused=[]
for family,key,a in pages:
 original=a.tobytes();opts=[((),False),((1,),False),((1,),True),((1,1),True)]
 if family=='weather-air':opts.extend([((1,1325),True),((1,53,1325),True)])
 elif family=='mnist':opts.extend([((1,28),True),((28,784),True)])
 elif family=='sift':opts.append(((1,128),True))
 modes={}
 for ls,zig in opts:
  t=transform(a,ls,zig)
  for n,codec in codecs.items():
   if n=='entropy' and a.dtype.itemsize not in (1,2):
    refused.append(dict(family=family,key=key,mode=n,width=a.dtype.itemsize,reason='official entropy numeric width refusal observed for width4; restrict to 1/2'))
    continue
   try:b,plain=codec.run(t)
   except RuntimeError as e:
    if n!='entropy' or 'Input does not respect conditions' not in str(e):raise
    refused.append(dict(family=family,key=key,mode=n,width=a.dtype.itemsize,reason=str(e).splitlines()[1]));continue
   got=restore(np.frombuffer(plain,a.dtype),ls,zig);assert got.tobytes()==original,(family,key,n,ls,zig)
   modes[f'{n}/{ls}/{zig}']=len(b)+(0 if not ls else 3+2*len(ls))
 best=min(modes,key=modes.get);results.append(dict(family=family,key=key,sha=hashlib.sha256(original).hexdigest(),raw=len(original),best=best,modes=modes))
out=dict(openzl=zl.LIBRARY_VERSION_NUMBER,source_sha=man['payload_sha'],sources=sources,results=results,refused=refused)
(P/'studies/5406/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
for family in sorted({v['family']for v in results}):
 x=[r for r in results if r['family']==family];print(family,len(x),sum(r['raw']for r in x),sum(r['modes']['numeric7/()/False']for r in x),sum(r['modes'][r['best']]for r in x),collections.Counter(r['best']for r in x))
