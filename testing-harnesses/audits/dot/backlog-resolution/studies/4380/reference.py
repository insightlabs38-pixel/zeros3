"""Independent GRIB2 complex packing 5.2/7.2 actual wave field, exact original wire."""
import pathlib,sys,json,hashlib,struct,math,collections,numpy as np,eccodes as e
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
r=next(r for r in json.loads(pathlib.Path('studies/4375/out/result.json').read_text())['rows'] if r['file']=='ds.waveh.5.grib')
m=r['messages'][0];f=m['fields'][0];b=(root/r['file']).read_bytes();assert sha(b)==r['sha']
sec={x['offset']:b[x['offset']:x['offset']+x['length']] for x in m['sections']};rep=sec[f['representation']];wire=sec[f['data']][5:]
def u(x):return int.from_bytes(x,'big')
def signmag(x):
 n=u(x);s=1<<(8*len(x)-1);return -(n&(s-1)) if n&s else n
assert len(rep)==47 and f['packing']==2 and rep[21]==1 and f['bitmapType']==255
ref=struct.unpack('>f',rep[11:15])[0];E=signmag(rep[15:17]);D=signmag(rep[17:19]);rb=rep[19];mode=rep[22];ng=u(rep[31:35]);wr,wb=rep[35:37];lr=u(rep[37:41]);inc=rep[41];last=u(rep[42:46]);lb=rep[46];count=f['values']
assert mode==1 and E==0 and D==1 and ref==0
bits=np.unpackbits(np.frombuffer(wire,dtype=np.uint8));pos=0
def take(n,w):
 global pos
 k=n*w;assert pos+k<=len(bits)
 if w==0:x=np.zeros(n,dtype=np.uint64)
 else:x=bits[pos:pos+k].reshape(n,w).astype(np.uint64)@(np.uint64(1)<<np.arange(w-1,-1,-1,dtype=np.uint64))
 pos+=k;return x
def align():
 global pos
 q=(-pos)%8;assert not np.any(bits[pos:pos+q]);pos+=q
def emit(x,w,pad=False):
 x=np.asarray(x,dtype=np.uint64)
 if w==0:assert not np.any(x);p=np.empty(0,dtype=np.uint8)
 else:assert np.all(x<np.uint64(1<<w));p=((x[:,None]>>np.arange(w-1,-1,-1,dtype=np.uint64))&1).astype(np.uint8).ravel()
 if pad:p=np.concatenate((p,np.zeros((-len(p))%8,dtype=np.uint8)))
 return p
refs=take(ng,rb);align();ws=take(ng,wb);align();ls=take(ng,lb);align();headerBits=pos
widths=ws+wr;lengths=ls*inc+lr;lengths[-1]=last;assert int(lengths.sum())==count
codes=np.zeros(count,dtype=np.uint32);missing=np.zeros(count,dtype=np.uint8);at=0;plans=[];payload=[]
for j,(gr,width,n) in enumerate(zip(refs,widths,lengths)):
 gr,width,n=int(gr),int(width),int(n);assert width<=32 and n>0
 if width==0:
  if gr==(1<<rb)-1:missing[at:at+n]=1
  else:codes[at:at+n]=gr
 else:
  a=take(n,width);miss=a==(1<<width)-1;codes[at:at+n]=np.where(miss,0,a+gr).astype(np.uint32);missing[at:at+n]=miss
 at+=n
assert at==count;align();assert pos==len(bits)
values=(codes.astype(np.float64)+ref)*10.0**(-D)
with (root/r['file']).open('rb') as fd:
 g=e.codes_grib_new_from_file(fd)
 try:
  mb=e.codes_get(g,'missingValue');expected=e.codes_get_array(g,'values');assert len(expected)==count
  assert int(missing.sum())==e.codes_get(g,'numberOfMissing');values[missing.astype(bool)]=mb
  assert sha(values.astype('>f8').tobytes())==sha(np.asarray(expected,dtype='>f8').tobytes())
 finally:e.codes_release(g)
at=0
for gr,width,n in zip(refs,widths,lengths):
 gr,width,n=int(gr),int(width),int(n);v=codes[at:at+n].astype(np.uint64);m=missing[at:at+n].astype(bool)
 if width==0:
  assert np.all(m) if gr==(1<<rb)-1 else not np.any(m) and np.all(v==gr)
 else:
  assert np.all(v[~m]>=gr);x=np.where(m,np.uint64((1<<width)-1),v-np.uint64(gr));assert np.all(x[~m]<(1<<width)-1);payload.append(emit(x,width))
 at+=n
head=np.concatenate([emit(refs,rb,True),emit(ws,wb,True),emit(ls,lb,True)]);assert len(head)==headerBits
rebuilt=np.packbits(np.concatenate([head,*payload])).tobytes();assert rebuilt==wire
print(json.dumps(dict(file=r['file'],sourceSHA=r['sha'],wireOffset=f['data']+5,wireBytes=len(wire),wireSHA=sha(wire),points=count,missing=int(missing.sum()),present=count-int(missing.sum()),missingSHA=sha(missing.tobytes()),codeSHA=sha(codes.astype('>u4').tobytes()),valueSHA=sha(values.astype('>f8').tobytes()),ref=ref,binary=E,decimal=D,refBits=rb,widthRef=wr,widthBits=wb,lengthRef=lr,lengthInc=inc,lastLength=last,lengthBits=lb,groups=ng,descriptorBytes=headerBits//8,descriptorSHA=sha(wire[:headerBits//8]),groupLengths=dict(min=int(lengths.min()),max=int(lengths.max())),widths=dict(sorted(collections.Counter(map(int,widths)).items())),constantGroups=int(np.sum(widths==0)),lastScaledLength=int(ls[-1])),separators=(',',':')))
