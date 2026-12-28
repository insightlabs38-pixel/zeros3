import pathlib,sys,json,csv,struct,hashlib,time,numpy as np,zstandard
from collections import defaultdict
root=pathlib.Path(sys.argv[1]);pins={'seattle-weather.csv':'0845078a290b48e3149ab8639966824110a251db4e06fc144c06ebb534af23be','stocks.csv':'f9953ac6693e587476b4ebf2f0b00d9bb95371ca8c39da4cc6155077b3e417cd','cars.json':'f686a53678b21f4231e2f6a5ba7ce5761d9d39204fccdea1caa29fb8c460e319','airports.csv':'caeb10d97cf2946792f7f2b4e28b692c655bb6c5f0a8e048ea3625b538266dd3'}
for f,h in pins.items():assert hashlib.sha256((root/f).read_bytes()).hexdigest()==h
s=pathlib.Path('studies/3158/alp-golden-oracle.py').read_text();exec(s[s.index('def alp('):s.index('p=pathlib.Path(sys.argv[1])')])
sources={}
def col(rows,key,name):
 vals=[float(r[key]) for r in rows if r.get(key) not in ('',None)]
 if vals:sources[name]=vals
w=list(csv.DictReader((root/'seattle-weather.csv').open()))
for k in ['precipitation','temp_max','temp_min','wind']:col(w,k,'weather/'+k)
stocks=list(csv.DictReader((root/'stocks.csv').open()))
for k in sorted({r['symbol'] for r in stocks}):col([r for r in stocks if r['symbol']==k],'price','stocks/'+k)
cars=json.loads((root/'cars.json').read_text())
for k in ['Miles_per_Gallon','Horsepower','Acceleration','Displacement']:col(cars,k,'cars/'+k)
air=list(csv.DictReader((root/'airports.csv').open()))
for k in ['latitude','longitude']:col(air,k,'airports/'+k)
def encode(a,vs):
 w=a.dtype.itemsize;log=vs.bit_length()-1;pos=np.array([float('1e'+str(i)) for i in range(11 if w==4 else 19)],dtype=a.dtype);neg=np.array([float('1e-'+str(i)) for i in range(len(pos))],dtype=a.dtype)
 ints=np.dtype('<i'+str(w));bits=np.dtype('<u'+str(w));m=a.view(bits);b=[];exn=0
 for i in range(0,len(a),vs):
  v=a[i:i+vs];raw=v.view(bits);best=None
  for e in range(len(pos)):
   for f in range(e+1):
    with np.errstate(over='ignore',invalid='ignore'):
     y=np.rint(v.astype(np.float64)*10.0**(e-f));valid=np.isfinite(y)&(y>=-(2.0**(w*8-1)))&(y<2.0**(w*8-1))
     z=np.zeros(len(v),dtype=ints);z[valid]=y[valid].astype(ints)
     dec=((z.astype(a.dtype)*pos[f]).astype(a.dtype)*neg[e]).astype(a.dtype)
    ok=valid&(dec.view(bits)==raw);ix=np.flatnonzero(~ok);good=z[ok];frame=int(good.min()) if len(good) else 0;hi=int(good.max()) if len(good) else 0;bw=(hi-frame).bit_length();size=5+w+(len(v)*bw+7)//8+len(ix)*(2+w)
    if best is None or size<best[0]:
     best=(size,e,f,frame,bw,z.copy(),ix.copy())
  size,e,f,frame,bw,z,ix=best;z[ix]=frame;deltas=[int(q)-frame for q in z];packed=sum(q<<(j*bw) for j,q in enumerate(deltas)).to_bytes((len(v)*bw+7)//8,'little')
  vraw=struct.pack('<BBH',e,f,len(ix))+frame.to_bytes(w,'little',signed=True)+bytes([bw])+packed+ix.astype('<u2').tobytes()+raw[ix].tobytes();assert len(vraw)==size
  exn+=len(ix);b.append(vraw)
 offs=[];at=4*len(b)
 for v in b:offs.append(at);at+=len(v)
 wire=b'\x00\x00'+bytes([log])+struct.pack('<i',len(a))+struct.pack('<'+'I'*len(offs),*offs)+b''.join(b)
 nn,lg,decoded,_=alp(wire,w);assert nn==len(a) and decoded==a.tobytes()
 return wire,exn
zc=zstandard.ZstdCompressor(level=3);rows=[]
for name,values in sources.items():
 for w in [4,8]:
  a=np.asarray(values,dtype='<f'+str(w));raw=a.tobytes();bss=np.frombuffer(raw,dtype='u1').reshape(-1,w).T.copy().tobytes()
  for vs in [32,1024,4096]:
   t=time.monotonic();wire,ex=encode(a,vs);elapsed=time.monotonic()-t
   rows.append(dict(source=name,width=w,values=len(a),vector=vs,raw=len(raw),plain_zstd=len(zc.compress(raw)),bss_zstd=len(zc.compress(bss)),alp=len(wire),alp_zstd=len(zc.compress(wire)),exceptions=ex,seconds=elapsed,source_bits_sha=hashlib.sha256(raw).hexdigest(),alp_sha=hashlib.sha256(wire).hexdigest()))
print(json.dumps(dict(rows=rows,note='Actual public numeric data; internal reference encoder, not Arrow/Parquet production output. Nulls excluded explicitly; f32 conversion identified. Whole column single page, no Parquet framing.'),indent=2))
