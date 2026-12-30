"""Actual explicit bitmap rank/select and selected packed ordinal spans."""
import pathlib,sys,json,hashlib,collections,bisect,random,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
physical=json.load(open('studies/4375/out/result.json'))['rows'];external=json.load(open('studies/4376/out/result.json'))['rows']
rows=[];sizes=(64,256,512,1024,4096)
for r,e in zip(physical,external):
 b=(root/r['file']).read_bytes();assert sha(b)==r['sha']
 for m,q in zip(r['messages'],e['messages']):
  if not q['bitmapPresent']:continue
  f=m['fields'][0];bs=next(s for s in m['sections'] if s['offset']==(f['bitmap'] if m['edition']==1 else f['bitmapRef']));z=b[bs['offset']:bs['offset']+bs['length']]
  assert sha(z)==bs['sha']
  prefix=6;raw=z[prefix:];n=q['numberOfDataPoints'];bits=np.unpackbits(np.frombuffer(raw,dtype=np.uint8));assert not np.any(bits[n:]);bits=bits[:n];assert sha(bits.tobytes())==q['bitmapSHA'] and int(bits.sum())==q['presentCount']
  present=np.flatnonzero(bits);rank=np.concatenate(([0],np.cumsum(bits,dtype=np.int64)));rng=random.Random(4405+n+m['offset'])
  ranges=[(0,n),(n,n),(0,0)];select=[0,len(present)-1] if len(present) else []
  for k in (1,16,64,256):
   if k>n:continue
   for _ in range(8):lo=rng.randrange(n-k+1);ranges.append((lo,lo+k))
  if len(present):
   for _ in range(24):select.append(rng.randrange(len(present)))
  out=dict(file=r['file'],offset=m['offset'],edition=m['edition'],bitmapOffset=bs['offset']+prefix,bitmapBytes=len(raw),bitmapSHA=sha(raw),maskSHA=q['bitmapSHA'],points=n,present=len(present),ranges=[dict(lo=lo,hi=hi,packedLo=int(rank[lo]),packedHi=int(rank[hi])) for lo,hi in ranges],select=[dict(rank=k,point=int(present[k])) for k in select],arms=[])
  for stride in sizes:
   boundaries=list(range(0,n,stride))+[n];counts=[int(rank[x]) for x in boundaries]
   def getrank(i):
    j=bisect.bisect_right(boundaries,i)-1;a=boundaries[j];return counts[j]+int(bits[a:i].sum()),(i-a+7)//8
   rankRead=0;selectRead=0
   for lo,hi in ranges:
    a,na=getrank(lo);b0,nb=getrank(hi);assert a==rank[lo] and b0==rank[hi];rankRead+=na+nb
   for k in select:
    j=bisect.bisect_right(counts,k)-1;a,z=boundaries[j],boundaries[j+1];idx=np.flatnonzero(bits[a:z]);i=a+int(idx[k-counts[j]]);assert i==present[k];selectRead+=(z-a+7)//8
   out['arms'].append(dict(stride=stride,checkpoints=len(counts),bytes=4*len(counts),rankRead=rankRead,selectRead=selectRead))
  rows.append(out)
print(json.dumps({'rows':rows,'fields':len(rows),'points':sum(r['points'] for r in rows),'present':sum(r['present'] for r in rows),'rangeQueries':sum(len(r['ranges']) for r in rows),'selectQueries':sum(len(r['select']) for r in rows),'rawBitmap':sum(r['bitmapBytes'] for r in rows)},separators=(',',':')))
