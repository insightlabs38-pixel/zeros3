import pathlib,sys,json,hashlib,struct,collections,ctypes as C
import numpy as np
root=pathlib.Path(sys.argv[1]);encoded=pathlib.Path(sys.argv[2])
meta=json.loads(pathlib.Path('studies/4271/out/result.json').read_text());prior=json.loads(pathlib.Path('studies/4188/out/result.json').read_text());fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
sha=lambda b:hashlib.sha256(b).hexdigest()
lib=C.CDLL('libcfitsio.so.10');I=C.c_int;L=C.c_long;P=C.c_void_p
lib.fits_hcompress64.argtypes=[P,I,I,I,P,C.POINTER(L),C.POINTER(I)];lib.fits_hcompress64.restype=I
# Fixed, publicly documented interoperability codebook, not a copied decoder.
codewords=['111110','000','001','1000','010','1001','11010','11011','011','11100','1010','11101','1011','11110','111111','1100']
lookup={v:i for i,v in enumerate(codewords)}
class Bits:
 def __init__(self,b):self.b=b;self.at=0
 def read(self,n):
  assert self.at+n<=len(self.b)*8
  x=0
  for _ in range(n):
   x=x*2+((self.b[self.at//8]>>(7-self.at%8))&1);self.at+=1
  return x
 def huff(self):
  s=''
  for _ in range(6):
   s+=str(self.read(1))
   if s in lookup:return lookup[s]
  raise ValueError('code')
 def align(self):
  n=(-self.at)%8;assert self.read(n)==0
def expand(masks,h,w):
 # Each source symbol identifies 2x2 locations in row-major order.
 out=[0]*(h*w);cols=(w+1)//2
 for r in range(h):
  for c in range(w):
   q=masks[(r//2)*cols+c//2];out[r*w+c]=(q>>(3-2*(r%2)-(c%2)))&1
 return out
def plane(bits,h,w):
 gh,gw=(h+1)//2,(w+1)//2;mode=bits.read(4)
 if mode==0:masks=[bits.read(4) for _ in range(gh*gw)]
 else:
  assert mode==15
  levels=[(gh,gw)]
  while max(levels[-1])>1:
   a,b=levels[-1];levels.append(((a+1)//2,(b+1)//2))
  masks=[bits.huff()]
  for a,b in reversed(levels[:-1]):
   masks=expand(masks,a,b)
   for j in range(len(masks)-1,-1,-1):
    if masks[j]:masks[j]=bits.huff()
 return mode,expand(masks,h,w)
def coefficients(z):
 magic,h,w,sc,dc,a,b,c=struct.unpack('>2siiiqBBB',z[:25]);assert magic==b'\xdd\x99' and sc==0
 bits=Bits(z[25:]);coef=np.zeros((h,w),dtype=np.int64);hr,wc=(h+1)//2,(w+1)//2;counts=collections.Counter()
 for y,x,dh,dw,n in [(0,0,hr,wc,a),(0,wc,hr,w-wc,b),(hr,0,h-hr,wc,b),(hr,wc,h-hr,w-wc,c)]:
  q=coef[y:y+dh,x:x+dw]
  for k in range(n-1,-1,-1):
   mode,values=plane(bits,dh,dw);counts[mode]+=1
   q|=np.asarray(values,dtype=np.int64).reshape(dh,dw)<<k
 assert bits.read(4)==0;bits.align();mag=coef.copy();assert mag[0,0]==0
 for i in range(coef.size):
  if coef.flat[i] and bits.read(1):coef.flat[i]=-coef.flat[i]
 bits.align();assert bits.at==len(bits.b)*8;coef[0,0]=dc
 return coef,mag,counts
rows=[]
for f in meta:
 p=next(x for x in prior if x['algo']=='HCOMPRESS_1' and x['status']=='exact' and f["file"]==f'{x["file"]}-{x["hdu"]}-HCOMPRESS_1.fits')
 original=(root/p['file']).read_bytes();info=next(q for q in fit['sources'] if q['name']==p['file'])['physical'][p['hdu']]
 w=info['bitpix']//8;nx,ny=info['axes'];raw=original[info['data']:info['data']+info['logical']];assert sha(raw)==p['rawSHA'];source=np.frombuffer(raw,dtype='>i'+str(w)).reshape(ny,nx)
 b=(encoded/f['file']).read_bytes();assert sha(b)==f['sourceSHA'];tx,ty=f['tile'];gx=(nx+tx-1)//tx;counts=collections.Counter();tiles=[];sameWire=0;maxMag=0
 for q in f['tiles']:
  i=q['row'];dx,dy=q['shape'];x,y=i%gx*tx,i//gx*ty;z=b[q['offset']:q['offset']+q['wireBytes']];assert sha(z)==q['wireSHA']
  co,mag,cc=coefficients(z);counts.update(cc);a=source[y:y+dy,x:x+dx].astype('=i8').copy();buf=C.create_string_buffer(a.size*32+4096);n=L(len(buf));st=I()
  rc=lib.fits_hcompress64(P(a.ctypes.data),dx,dy,0,C.cast(buf,P),C.byref(n),C.byref(st));assert rc==0 and st.value==0
  assert np.array_equal(a,mag),(f['file'],i,int(np.count_nonzero(a!=mag)),int(np.abs(a-mag).max()))
  sameWire+=buf.raw[:n.value]==z;maxMag=max(maxMag,int(mag.max()))
  tiles.append(dict(row=i,coeffSHA=sha(co.astype('>i8').tobytes()),magnitudeSHA=sha(mag.astype('>i8').tobytes()),nonzero=int(np.count_nonzero(mag)),negative=int(np.count_nonzero(co<0)),modes=dict(cc)))
 rows.append(dict(file=f['file'],tiles=tiles,modeCounts=dict(counts),exactWireReencode=sameWire,maxMagnitude=maxMag))
 print(f['file'],len(tiles),sameWire,file=sys.stderr)
print(json.dumps(rows,separators=(',',':')))
