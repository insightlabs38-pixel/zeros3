"""Exact selective GRIB restart page -> independent HDF5 chunk restoration."""
import pathlib,sys,hashlib,json,math,ctypes as C,struct,collections,statistics
import numpy as np
root=pathlib.Path(sys.argv[1]);roots={4443:pathlib.Path(sys.argv[2]),4451:pathlib.Path(sys.argv[3])};sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4408/reference.py').read_text();exec(s[s.index("lib=C.CDLL"):s.index('def signmag')])
s=pathlib.Path('studies/4443/producer.py').read_text();exec(s[s.index('libsz=C.CDLL'):s.index('rows=[]\nfor qi')].replace('P,C.POINTER(SZ),P,SZ,C.POINTER(Params)','C.c_void_p,C.POINTER(C.c_size_t),C.c_void_p,C.c_size_t,C.POINTER(Params)').replace("('options_mask',I),('bits_per_pixel',I),('pixels_per_block',I),('pixels_per_scanline',I)","('options_mask',C.c_int),('bits_per_pixel',C.c_int),('pixels_per_block',C.c_int),('pixels_per_scanline',C.c_int)").replace('f.restype=I','f.restype=C.c_int').replace('size=SZ(n)','size=C.c_size_t(n)'))
allq={n:json.load(open(f'studies/{n}/out/result.json'))['rows'] for n in roots};index={r['file']:r for r in json.load(open('studies/4441/out/result.json'))['rows'] if r['sourceStudy']==4408}
def normalize(z,a,b):
 n=b-a;shift=a%8;pad=(-n)%8
 v=(int.from_bytes(z,'big')>>(len(z)*8-shift-n))&((1<<n)-1)
 return (v<<pad).to_bytes((n+7)//8,'big')
rows=[]
for q in json.load(open('studies/4408/out/result.json'))['rows']:
 source=(root/q['file']).read_bytes();assert sha(source)==q['sourceSHA'];wire=source[q['wireOffset']:q['wireOffset']+q['wireBytes']];assert sha(wire)==q['wireSHA'];width=q['width'];stride=1 if width<=8 else 2 if width<=16 else 3 if width<=24 else 4
 maps=[]
 for variant in index[q['file']]['variants'][:2]:
  m=[]
  for p in variant['pages']:
   z=wire[p['bit']//8:(p['end']+7)//8];assert sha(z)==p['sha'];d,_=aec_call(normalize(z,p['bit'],p['end']),(p['b']-p['a'])*stride,width,q['block'],q['rsi'],q['flags'],True)
   x=np.asarray([int.from_bytes(d[i:i+stride],'big') for i in range(0,len(d),stride)],dtype=np.uint32);assert sha(x.astype('>u4').tobytes())==p['codeSHA'];m.append((p,x,len(z)))
  maps.append(m)
 files=[]
 for study,qq in allq.items():
  for f in qq:
   if f['source']!=q['file']:continue
   data=(roots[study]/f['file']).read_bytes();assert sha(data)==f['fileSHA'];typ=f.get('kind','U');dtype=np.dtype(('<' if f['endian']=='LE' else '>')+{'U':'u','I':'i','F':'f'}[typ]+str(f['bits']//8));shape=f['shape'];chunk=f['chunk'];params=f['params'];p0=Params(params[0],params[2],params[1],params[3])
   out=[]
   for c in f['chunks']:
    r,col=c['row'],c['col'];nal=min(chunk[1],shape[1]-col);intervals=[]
    for j in range(min(chunk[0],shape[0]-r)):
     a=(r+j)*shape[1]+col;b=min(a+nal,q['count'])
     if b>a:intervals.append((j,a,b))
    results=[]
    for m in maps:
     ids=set()
     target=np.zeros(chunk,dtype=dtype);work=read=0
     for j,a,b in intervals:
      for k,(p,x,nb) in enumerate(m):
       if p['a']>=b or p['b']<=a:continue
       ids.add(k);lo=max(a,p['a']);hi=min(b,p['b']);v=x[lo-p['a']:hi-p['a']]
       value=v if typ=='U' else v.astype(np.int64)-(1<<(width-1)) if typ=='I' else (np.ldexp(v.astype(np.float64),q['binary'])+q['ref'])*10.0**(-q['decimal'])
       target[j,lo-a:hi-a]=value
     for k in ids:
      p,x,nb=m[k];read+=nb;work+=len(x)
     raw=target.tobytes();assert sha(raw)==c['rawSHA'],(f['file'],r,col)
     if c['mask']&1:z=raw
     else:
      status,z=szcall(raw,len(raw)*3+65536,p0,False);assert status==0;z=struct.pack('<I',len(raw))+z
     assert sha(z)==c['wireSHA'] and data[c['offset']:c['offset']+c['wireBytes']]==z
     results.append(dict(pages=len(ids),sourceRead=read,sourceDecode=work))
    out.append(dict(row=r,col=col,wireBytes=c['wireBytes'],rawBytes=c['rawBytes'],fullSourceBytes=len(wire),variants=results))
   files.append(dict(file=f['file'],study=study,chunks=out))
 if files:
  rows.append(dict(source=q['file'],files=files));print(q['file'],len(files),file=sys.stderr,flush=True)
chunks=[c for r in rows for f in r['files'] for c in f['chunks']]
summary=[dict(group=g,reads=sum(c['variants'][i]['sourceRead'] for c in chunks),work=sum(c['variants'][i]['sourceDecode'] for c in chunks),medianAmplification=statistics.median(c['variants'][i]['sourceRead']/c['wireBytes'] for c in chunks),maxAmplification=max(c['variants'][i]['sourceRead']/c['wireBytes'] for c in chunks)) for i,g in enumerate((1,4))]
print(json.dumps(dict(rows=rows,chunks=len(chunks),targetBytes=sum(c['wireBytes'] for c in chunks),targetRawBytes=sum(c['rawBytes'] for c in chunks),fullSourceBytes=sum(c['fullSourceBytes'] for c in chunks),summary=summary),separators=(',',':')))
