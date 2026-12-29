import json,sys,hashlib,collections,zlib
raw=json.load(open(sys.argv[1]));versions=[x for x in raw if not x.get('unavailable')];n=len(versions);assert n>64
names={}
for i,x in enumerate(versions):
 for row in x['result']['Rows']:
  h,nbytes=row['SHA'],row['Length'];mask,old=names.get(h,(0,nbytes));assert old==nbytes;names[h]=(mask|1<<i,nbytes)
freq=collections.Counter(v[0] for v in names.values())
classes=[0]+sorted(freq);k=len(classes);rb=(n+7)//8
parentbytes=max(1,((k-1).bit_length()+7)//8);posbytes=max(1,((n-1).bit_length()+7)//8)
maskall=(1<<n)-1
def poslist(m):
 return [i for i in range(n) if m>>i&1]
def maskcode(mask):
 a=poslist(mask);b=poslist(maskall^mask)
 raw=b'\x00'+mask.to_bytes(rb,'little')
 def sparse(tag,ls):return bytes([tag])+len(ls).to_bytes(posbytes,'little')+b''.join(i.to_bytes(posbytes,'little') for i in ls)
 return min((raw,sparse(1,a),sparse(2,b)),key=lambda x:(len(x),x))
def decode_mask(s):
 tag=s[0]
 if tag==0:assert len(s)==1+rb;return int.from_bytes(s[1:],'little')
 assert tag in (1,2);count=int.from_bytes(s[1:1+posbytes],'little');assert len(s)==1+posbytes*(1+count)
 v=0
 for j in range(count):
  i=int.from_bytes(s[1+(j+1)*posbytes:1+(j+2)*posbytes],'little');assert i<n and not v>>i&1;v|=1<<i
 return v if tag==1 else maskall^v
def encode_offsets(records):
 offsets=[0]
 for b in records:offsets.append(offsets[-1]+len(b))
 width=max(1,(offsets[-1].bit_length()+7)//8)
 index=b''.join(i.to_bytes(width,'little') for i in offsets)
 payload=b''.join(records)
 def get(i):
  a=int.from_bytes(index[i*width:(i+1)*width],'little');b=int.from_bytes(index[(i+1)*width:(i+2)*width],'little')
  return payload[a:b]
 return len(index),len(payload),get
direct=[maskcode(m) for m in classes[1:]]
di,dp,get=encode_offsets(direct)
for i,m in enumerate(classes[1:]):assert decode_mask(get(i))==m
# Complete-graph Prim, small measured class set only. Weight Hamming; no claim global encoded-byte optimum.
par=[-1]*k;score=[n+1]*k;score[0]=0;done=[False]*k;chosen=[]
for z in range(k):
 i=min((j for j in range(k) if not done[j]),key=lambda j:(score[j],j));done[i]=True;chosen.append(i)
 for j in range(k):
  if done[j]:continue
  d=(classes[i]^classes[j]).bit_count()
  if d<score[j]:score[j]=d;par[j]=i
hamming=sum(score)
arms=[]
for maxdepth in (1,2,4,8,0):
 p=par[:];depth=[0]*k;records=[b'']*(k-1)
 for i in chosen[1:]:
  j=p[i]
  # Prefer direct if parent binding plus delta costs no less; cap depth independently.
  delta=maskcode(classes[i]^classes[j])
  direct=maskcode(classes[i])
  if (maxdepth and depth[j]>=maxdepth) or len(delta)+parentbytes>=len(direct):
   j=0;delta=direct
  p[i]=j;depth[i]=depth[j]+1
  records[i-1]=j.to_bytes(parentbytes,'little')+delta
 ix,pay,read=encode_offsets(records)
 def restore(i):
  x=0;steps=0
  while i:
   b=read(i-1);i=int.from_bytes(b[:parentbytes],'little');x^=decode_mask(b[parentbytes:]);steps+=1;assert steps<=k
  return x,steps
 totalsteps=0;h=hashlib.sha256()
 for i,m in enumerate(classes[1:],1):
  got,walk=restore(i);assert got==m and walk==depth[i];totalsteps+=walk*freq[m];h.update(got.to_bytes(rb,'little'))
 arms.append({'maxDepth':maxdepth,'actualMaxDepth':max(depth),'weightedSteps':totalsteps,'payload':pay,'offsets':ix,'total':pay+ix,'exactClasses':k-1,'digest':h.hexdigest()})
assert len({x['digest'] for x in arms})==1
out={'roots':n,'names':len(names),'classes':k-1,'rawTable':(k-1)*rb,'zlibRawTable':len(zlib.compress(b''.join(m.to_bytes(rb,'little')for m in classes[1:]))),'sparseDensePayload':dp,'sparseDenseOffsets':di,'completeMSTHamming':hamming,'parentBytes':parentbytes,'positionBytes':posbytes,'arms':arms}
print(json.dumps(out,sort_keys=True,separators=(',',':')))
