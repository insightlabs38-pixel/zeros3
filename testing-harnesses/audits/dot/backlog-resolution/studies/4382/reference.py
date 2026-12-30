"""General independent reduced GRIB2 complex/spatial group and exact wire replay controls."""
import pathlib,sys,json,hashlib,struct,math,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4375/reference.py').read_text();exec(s[s.index('def u('):s.index('rows=[]\nfor f in')])
def signmag(x):
 n=u(x);s=1<<(8*len(x)-1);return -(n&(s-1)) if n&s else n
def emit(x,w,pad=False):
 x=np.asarray(x,dtype=np.uint64)
 if w==0:assert not np.any(x);p=np.empty(0,dtype=np.uint8)
 else:assert np.all(x<np.uint64(1<<w));p=((x[:,None]>>np.arange(w-1,-1,-1,dtype=np.uint64))&1).astype(np.uint8).ravel()
 if pad:p=np.concatenate((p,np.zeros((-len(p))%8,dtype=np.uint8)))
 return p
def parse(b,q):
 ms,_=messages(b);assert len(ms)==1;f=ms[0]['fields'][0];sec={s['offset']:b[s['offset']:s['offset']+s['length']] for s in ms[0]['sections']};rep=sec[f['representation']];wire=sec[f['data']][5:]
 template=f['packing'];assert template in (2,3) and rep[21]==1 and f['bitmapType']==255
 ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);rb=rep[19];mode=rep[22];ng=u(rep[31:35]);wr,wb=rep[35:37];lr=u(rep[37:41]);inc=rep[41];last=u(rep[42:46]);lb=rep[46];count=f['values']
 assert mode in (0,1,2);order=0 if template==2 else rep[47];extra=0 if template==2 else rep[48];assert order in (0,1,2)
 if order:assert extra>0
 prefix=wire[:(order+1)*extra] if order else b'';first=[u(prefix[i*extra:(i+1)*extra]) for i in range(order)];minimum=signmag(prefix[order*extra:(order+1)*extra]) if order else 0
 bits=np.unpackbits(np.frombuffer(wire[len(prefix):],dtype=np.uint8));pos=0
 def take(n,w):
  nonlocal pos
  k=n*w;assert pos+k<=len(bits)
  if w==0:x=np.zeros(n,dtype=np.uint64)
  else:x=bits[pos:pos+k].reshape(n,w).astype(np.uint64)@(np.uint64(1)<<np.arange(w-1,-1,-1,dtype=np.uint64))
  pos+=k;return x
 def align():
  nonlocal pos
  n=(-pos)%8;assert not np.any(bits[pos:pos+n]);pos+=n
 refs=take(ng,rb);align();ws=take(ng,wb);align();ls=take(ng,lb);align();descriptorBits=pos
 widths=ws+wr;lengths=ls*inc+lr
 if ng:lengths[-1]=last
 assert int(lengths.sum())==count,(q['file'],ng,count,int(lengths.sum()))
 stored=np.zeros(count,dtype=np.int64);missing=np.zeros(count,dtype=np.uint8);at=0
 for gr,width,n in zip(refs,widths,lengths):
  gr,width,n=int(gr),int(width),int(n);assert width<=32 and n>=0
  if width==0:
   if mode and gr==(1<<rb)-1:missing[at:at+n]=1
   elif mode==2 and gr==(1<<rb)-2:missing[at:at+n]=2
   else:stored[at:at+n]=gr
  else:
   a=take(n,width);m=np.zeros(n,dtype=np.uint8)
   if mode:m[a==(1<<width)-1]=1
   if mode==2:m[a==(1<<width)-2]=2
   missing[at:at+n]=m;stored[at:at+n]=np.where(m,0,a+gr).astype(np.int64)
  at+=n
 align();assert pos==len(bits)
 codes=stored.copy();idx=np.flatnonzero(missing==0);dummy=[]
 if order:
  assert len(idx)>=order
  for i in range(order):dummy.append(int(stored[idx[i]]));codes[idx[i]]=first[i]
  for j in range(order,len(idx)):
   a=idx[j];prev=idx[j-1];codes[a]=stored[a]+minimum+codes[prev] if order==1 else stored[a]+minimum+2*codes[prev]-codes[idx[j-2]]
 assert np.all(codes>=0) and np.all(codes<=0xffffffff)
 vals=(np.ldexp(codes.astype(np.float64),E)+ref)*10.0**(-D);vals[missing!=0]=q['missingValue']
 g=e.codes_new_from_message(b)
 try:
  exp=np.asarray(e.codes_get_array(g,'values'),dtype='>f8');assert sha(exp.tobytes())==q['valueSHA'];assert int((missing!=0).sum())==q['numberOfMissing']
  assert sha(vals.astype('>f8').tobytes())==q['valueSHA'],(q['file'],order,int(np.count_nonzero(vals!=exp)),vals[:4],exp[:4])
 finally:e.codes_release(g)
 # Rebuild original group integers from semantic codes plus exactly recorded dummy values.
 again=codes.copy()
 if order:
  for j in range(order,len(idx)):
   a=idx[j];prev=idx[j-1];again[a]=codes[a]-codes[prev]-minimum if order==1 else codes[a]-2*codes[prev]+codes[idx[j-2]]-minimum
  for i in range(order):again[idx[i]]=dummy[i]
 assert np.array_equal(again,stored)
 at=0;payload=[]
 for gr,width,n in zip(refs,widths,lengths):
  gr,width,n=int(gr),int(width),int(n);v=again[at:at+n];m=missing[at:at+n]
  if width:
   x=v-gr
   if mode:x=np.where(m==1,(1<<width)-1,x)
   if mode==2:x=np.where(m==2,(1<<width)-2,x)
   assert np.all(x>=0);payload.append(emit(x,width))
  else:
   if mode and gr==(1<<rb)-1:assert np.all(m==1)
   elif mode==2 and gr==(1<<rb)-2:assert np.all(m==2)
   else:assert np.all(m==0) and np.all(v==gr)
  at+=n
 desc=np.concatenate((emit(refs,rb,True),emit(ws,wb,True),emit(ls,lb,True)));assert len(desc)==descriptorBits
 rebuilt=prefix+np.packbits(np.concatenate([desc,*payload])).tobytes();assert rebuilt==wire
 return dict(file=q['file'],sourceSHA=q['wireSHA'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),points=count,missing=int((missing!=0).sum()),codeSHA=sha(codes.astype('>u4').tobytes()),missingSHA=sha(missing.tobytes()),valueSHA=q['valueSHA'],ref=ref,binary=E,decimal=D,refBits=rb,widthRef=wr,widthBits=wb,lengthRef=lr,lengthInc=inc,lastLength=last,lengthBits=lb,groups=ng,mode=mode,order=order,extra=extra,first=first,minimum=minimum,dummy=dummy,lastScaledLength=int(ls[-1]) if ng else 0,descriptorBytes=descriptorBits//8)
rows=[]
for q in json.loads(pathlib.Path(sys.argv[2] if len(sys.argv)>2 else 'studies/4381/out/result.json').read_text()):
 if q.get('packingType') not in ('grid_complex','grid_complex_spatial_differencing'):continue
 b=(root/q['file']).read_bytes();assert sha(b)==q['wireSHA'];rows.append(parse(b,q));print(q['file'],rows[-1]['groups'],file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'fields':len(rows),'points':sum(r['points'] for r in rows),'wireBytes':sum(r['wireBytes'] for r in rows)},separators=(',',':')))
