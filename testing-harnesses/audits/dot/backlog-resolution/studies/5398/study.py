import bisect,hashlib,json,pathlib,random,itertools
import numpy as np,pyarrow as pa,pyarrow.parquet as pq
P=pathlib.Path(__file__).resolve().parents[2];root=pathlib.Path('/tmp/zs-tlc5398')
def append(out,a,b):
 if a>=b:return
 if out and out[-1][1]==a:out[-1][1]=b
 else:out.append([a,b])
def from_positions(pos):
 if not len(pos):return []
 splits=np.flatnonzero(np.diff(pos)!=1)
 starts=np.r_[0,splits+1];ends=np.r_[splits,len(pos)-1]
 return [[int(pos[a]),int(pos[b])+1] for a,b in zip(starts,ends)]
def allruns(mask):
 p=np.flatnonzero(np.diff(np.r_[False,mask,False]));return [[int(p[i]),int(p[i+1])] for i in range(0,len(p),2)]
def runemit(lo,hi,runs,prefix):
 if lo==hi:return [],0
 j=bisect.bisect_right(prefix,lo);out=[];visits=0
 while j<len(runs):
  start=prefix[j-1] if j else 0;a,b=runs[j]
  if start>=hi:break
  append(out,a+max(0,lo-start),a+min(b-a,hi-start));visits+=1;j+=1
 return out,visits
def select(rank,ws,prefix):
 i=bisect.bisect_right(prefix,rank);base=prefix[i-1] if i else 0;w=ws[i]
 for _ in range(rank-base):w&=w-1
 return i*64+(w&-w).bit_length()-1
def bitemit(lo,hi,ws,prefix):
 if lo==hi:return [],0
 a=select(lo,ws,prefix);b=select(hi-1,ws,prefix)+1
 out=[];visits=0
 for widx in range(a//64,(b-1)//64+1):
  w=ws[widx];offset=widx*64;start=max(0,a-offset);end=min(64,b-offset)
  w&=((1<<end)-1)^((1<<start)-1);visits+=1
  while w:
   low=(w&-w).bit_length()-1
   z=w>>low;length=(z^(z+1)).bit_length()-1
   append(out,offset+low,offset+low+length)
   w&=~(((1<<length)-1)<<low)
 return out,visits
results=[];source=[]
for path in sorted(root.glob('*.parquet')):
 t=pq.ParquetFile(path);n=t.metadata.num_rows;names=t.schema_arrow.names;source.append(dict(name=path.name,sha256=hashlib.sha256(path.read_bytes()).hexdigest(),rows=n,columns=len(names)))
 masks={name:np.empty(n,dtype=bool) for name in names};at=0
 for b in t.iter_batches(batch_size=131072):
  for i,name in enumerate(names):masks[name][at:at+b.num_rows]=np.asarray(b.column(i).is_valid(),dtype=bool)
  at+=b.num_rows
 assert at==n
 unique={}
 for name,a in masks.items():
  h=hashlib.sha256(np.packbits(a,bitorder='little').tobytes()).hexdigest();unique.setdefault(h,(a,[]))[1].append(name)
 nontrivial=[(names[0],a) for a,names in unique.values() if 0<a.sum()<len(a)]
 for (an,a),(bn,b) in itertools.combinations(nontrivial[:6],2):
  for op,v in (('and',a&b),('or',a|b)):
   h=hashlib.sha256(np.packbits(v,bitorder='little').tobytes()).hexdigest();unique.setdefault(h,(v,[]))[1].append(an+' '+op+' '+bn)
 for h,(a,names) in unique.items():
  nvalid=int(a.sum());pos=np.flatnonzero(a);runs=allruns(a);prefix=np.cumsum([b-a for a,b in runs]).tolist()
  packed=np.packbits(a,bitorder='little').tobytes();ws=[int.from_bytes(packed[i:i+8],'little') for i in range(0,len(packed),8)];bp=np.cumsum([w.bit_count() for w in ws]).tolist()
  assert (prefix[-1] if prefix else 0)==(bp[-1] if bp else 0)==nvalid
  qs=[(0,nvalid),(0,0),(nvalid,nvalid)]
  rng=random.Random(5397)
  for _ in range(100):
   i=rng.randrange(nvalid+1);j=min(nvalid,i+rng.choice([1,4,64,1024,nvalid//2+1]));qs.append((i,j))
  hv=hashlib.sha256();qrows=rr=br=outs=0
  for lo,hi in qs:
   expected=from_positions(pos[lo:hi]);r,rv=runemit(lo,hi,runs,prefix);b,bv=bitemit(lo,hi,ws,bp)
   assert r==b==expected,(path.name,names,lo,hi)
   qrows+=hi-lo;rr+=rv;br+=bv;outs+=len(expected);hv.update(json.dumps(expected,separators=(',',':')).encode()+b'\n')
  rb=len(runs)*16;bb=len(packed)+len(bp)*4
  results.append(dict(file=path.name,names=names,n=n,valid=nvalid,mask_sha=h,rank_windows=len(qs),output_sha=hv.hexdigest(),per_rank=qrows,run_visits=rr,bitmap_words=br,output_intervals=outs,run_bytes=rb,bitmap_rank_bytes=bb,choice='run' if rb<=bb else 'bitmap'))
out=dict(pyarrow=pa.__version__,sources=source,results=results)
(P/'studies/5398/out/reference.json').write_text(json.dumps(out,indent=2)+'\n')
print('source',source)
print('unique masks',len(results),'exact windows',sum(x['rank_windows'] for x in results),'output intervals',sum(x['output_intervals'] for x in results))
for x in results:print(x['file'],x['names'][:2],x['valid'],'run/bitmap bytes',x['run_bytes'],x['bitmap_rank_bytes'],'visits',x['per_rank'],x['run_visits'],x['bitmap_words'])
