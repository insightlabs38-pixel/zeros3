"""Exact authenticated recurrence checkpoint pages for actual spatial GRIB2 output."""
import pathlib,sys,json,hashlib,struct,math,bisect,random,zlib,numpy as np,eccodes as e
base=pathlib.Path(sys.argv[1]);control=pathlib.Path(sys.argv[2]);sha=lambda b:hashlib.sha256(b).hexdigest()
panel=[(base,q) for q in json.load(open('studies/4384/out/result.json'))['rows']]+[(control,q) for q in json.load(open('studies/4387/out/result.json'))['rows'] if q['order']>0]
rows=[]
for root,q in panel:
 b=(root/q['file']).read_bytes();assert sha(b)==q['sourceSHA'];wire=b[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(wire)==q['wireSHA']
 n=q['points'];ng=q['groups'];order=q['order'];prefix=(order+1)*q['extra'];bits=np.unpackbits(np.frombuffer(wire,dtype=np.uint8));pos=prefix*8
 def take(n,w):
  global pos
  k=n*w;assert pos+k<=len(bits)
  if w==0:x=np.zeros(n,dtype=np.uint64)
  else:x=bits[pos:pos+k].reshape(n,w).astype(np.uint64)@(np.uint64(1)<<np.arange(w-1,-1,-1,dtype=np.uint64))
  pos+=k;return x
 def align():
  global pos
  z=(-pos)%8;assert not np.any(bits[pos:pos+z]);pos+=z
 refs=take(ng,q['refBits']);align();widths=take(ng,q['widthBits'])+q['widthRef'];align();lengths=take(ng,q['lengthBits'])*q['lengthInc']+q['lengthRef'];lengths[-1]=q['lastLength'];align()
 starts=np.concatenate(([0],np.cumsum(lengths,dtype=np.int64)));offsets=pos+np.concatenate(([0],np.cumsum(lengths*widths,dtype=np.int64)));assert starts[-1]==n
 with (root/q['file']).open('rb') as fd:
  g=e.codes_grib_new_from_file(fd)
  try:truth=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');assert sha(truth.tobytes())==q['valueSHA'];missingValue=e.codes_get(g,'missingValue')
  finally:e.codes_release(g)
 def group(j,pbits,basebit):
  width=int(widths[j]);ref=int(refs[j]);num=int(lengths[j]);ab=int(offsets[j])-basebit
  if width==0:x=np.zeros(num,dtype=np.uint64)
  else:
   z=pbits[ab:ab+num*width];assert len(z)==num*width;x=z.reshape(num,width).astype(np.uint64)@(np.uint64(1)<<np.arange(width-1,-1,-1,dtype=np.uint64))
  m=np.zeros(num,dtype=np.uint8)
  if q['mode']:
   width1=q['refBits'] if width==0 else width;marks=ref if width==0 else x;top=(1<<width1)-1
   m=np.where(marks==top,1,m) if width else np.full(num,1 if marks==top else 2 if q['mode']==2 and marks==top-1 else 0,dtype=np.uint8)
   if q['mode']==2 and width:m=np.where(marks==top-1,2,m)
  stored=np.where(m,0,x+ref).astype(np.int64);return stored,m
 def recur(stored,m,state):
  seen,prev,last=state;out=np.zeros(len(stored),dtype=np.uint32)
  for i,(x,k) in enumerate(zip(stored,m)):
   if k:continue
   if seen<order:v=q['first'][seen]
   elif order==1:v=int(x)+q['minimum']+last
   else:v=int(x)+q['minimum']+2*last-prev
   assert 0<=v<=0xffffffff;out[i]=v;seen+=1;prev,last=last,v
  return out,(seen,prev,last)
 states=[];state=(0,0,0);codes=np.zeros(n,dtype=np.uint32);missing=np.zeros(n,dtype=np.uint8)
 for j in range(ng):
  states.append(state);stored,m=group(j,bits,0);c,state=recur(stored,m,state);a,z=int(starts[j]),int(starts[j+1]);codes[a:z]=c;missing[a:z]=m
 assert sha(codes.astype('>u4').tobytes())==q['codeSHA'] and sha(missing.tobytes())==q['missingSHA']
 rng=random.Random(4400+n+order);queries=[]
 for k in (1,4,64,4096):
  if k>n:continue
  for _ in range(8):a=rng.randrange(n-k+1);queries.append((a,a+k))
 queries.extend([(0,1),(n-1,n),(0,n)])
 arms=[]
 for pg in (4,16,64,256):
  pages=[];packing=struct.pack('>14qdd',n,ng,q['refBits'],q['widthRef'],q['widthBits'],q['lengthBits'],q['lengthRef'],q['lengthInc'],q['lastLength'],q['mode'],order,q['extra'],q['binary'],q['decimal'],q['ref'],missingValue);desc=wire[:pos//8];serial=bytearray(b'GCS1'+bytes.fromhex(q['wireSHA'])+hashlib.sha256(desc).digest()+hashlib.sha256(packing).digest()+struct.pack('>QQQ',len(wire),ng,pg))
  for j in range(0,ng,pg):
   end=min(ng,j+pg);a=int(offsets[j])//8;b0=(int(offsets[end])+7)//8;digest=sha(wire[a:b0]);state=states[j];serial.extend(struct.pack('>QII',*state)+bytes.fromhex(digest));pages.append((j,end,a,b0,digest,state))
  results=[]
  for lo,hi in queries:
   ga=bisect.bisect_right(starts,lo)-1;gz=bisect.bisect_left(starts,hi)-1;out=np.empty(hi-lo,dtype='>f8');cover=np.zeros(hi-lo,dtype=np.uint8);read=work=0
   for idx in range(ga//pg,gz//pg+1):
    a,z,bo,be,dig,state=pages[idx]
    with (root/q['file']).open('rb') as fd:fd.seek(q['wireOffset']+bo);raw=fd.read(be-bo)
    assert sha(raw)==dig;read+=len(raw);pbits=np.unpackbits(np.frombuffer(raw,dtype=np.uint8))
    for j in range(a,min(z,gz+1)):
     s,t=int(starts[j]),int(starts[j+1]);stored,m=group(j,pbits,bo*8);c,state=recur(stored,m,state);work+=len(c)
     l,r=max(s,lo),min(t,hi)
     if l<r:
      v=(np.ldexp(c[l-s:r-s].astype(np.float64),q['binary'])+q['ref'])*10.0**(-q['decimal']);v[m[l-s:r-s]!=0]=missingValue;out[l-lo:r-lo]=v;cover[l-lo:r-lo]+=1
   assert np.all(cover==1) and out.tobytes()==truth[lo:hi].tobytes()
   results.append(dict(lo=lo,hi=hi,wireRead=read,work=work,sha=sha(out.tobytes())))
  assert len(serial)==124+48*len(pages)
  arms.append(dict(pageGroups=pg,pages=len(pages),directoryBytes=len(serial),directoryZlib=len(zlib.compress(serial,9)),directorySHA=sha(serial),results=results))
 rows.append(dict(file=q['file'],sourceSHA=q['sourceSHA'],points=n,wireBytes=len(wire),descriptorBytes=pos//8,order=order,arms=arms));print(q['file'],ng,n,file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'fields':len(rows),'queries':sum(len(a['results']) for r in rows for a in r['arms'])},separators=(',',':')))
