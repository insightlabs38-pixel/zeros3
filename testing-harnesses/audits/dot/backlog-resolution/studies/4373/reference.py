"""Uniform source envelopes for exact five-codec FITS family comparison."""
import pathlib,sys,json,struct,hashlib,zlib,gzip,collections,tempfile,ctypes as C,numpy as np
root=pathlib.Path(sys.argv[1]);base=pathlib.Path(sys.argv[2]);alt=pathlib.Path(sys.argv[3])
# Use the exact native-independent previous prototype helper functions.
s=pathlib.Path('studies/4367/reference.py').read_text()
# Replace positional parsing only; retain previous format rules and external decode setup.
s=s[s.index('s=pathlib.Path'):s.index('rows=[]\nfor p in pmeta:')]
exec(s)
rice=C.CDLL('libcfitsio.so.10')
for w,suf in [(1,'_byte'),(2,'_short'),(4,'')]:
 f=getattr(rice,'fits_rcomp'+suf);f.argtypes=[P,I,P,I,I];f.restype=I
def rice_encode(b,w):
 a=np.frombuffer(b,dtype='>i'+str(w)).astype('=i'+str(w));out=C.create_string_buffer(len(b)*2+1024)
 f=getattr(rice,'fits_rcomp'+{1:'_byte',2:'_short',4:''}[w]);n=f(P(a.ctypes.data),len(a),C.cast(out,P),len(out),32);assert n>0;return out.raw[:n]
def gzip_wire(b,level):
 c=zlib.compressobj(level,zlib.DEFLATED,31);return c.compress(b)+c.flush()
def canonical(algo,tile,width,rec):
 raw=tile.astype('>i'+str(width)).tobytes()
 if algo==b'RICE_1':return rice_encode(raw,width)
 if algo in (b'GZIP_1',b'GZIP_2'):
  lane=np.frombuffer(raw,dtype='u1').reshape(-1,width).T.copy().tobytes() if algo==b'GZIP_2' else raw
  return gzip_wire(lane,rec[0])
 if algo==b'PLIO_1':return plio_encode(tile.ravel().tolist(),False)
 assert algo==b'HCOMPRESS_1';ds=tuple(rec[1:4]);n=ds[0]+2*ds[1]+ds[2];m=[15 if rec[4+j//8]&(1<<(j%8)) else 0 for j in range(n)]
 return hencode(tile.astype('=i8'),rec[0],ds,m)
# Previous source manifests: 4186 same raw families and 4271/4268 exact alternates.
groups=collections.defaultdict(list)
for f in json.loads(pathlib.Path('studies/4186/out/result.json').read_text()):
 groups[(f['original'],f['hdu'])].append((f['name'],f['algo'],f['axes'],f['geometry'],f['bitpix']//8,f['originalRawSHA'],f['outputSHA'],[dict(row=t['row'],offset=t['offset'],wireBytes=t['wireBytes'],wireSHA=t['wireSHA'],decodedSHA=t['decodedSHA']) for t in f['tileRows']],base))
for f in json.loads(pathlib.Path('studies/4188/out/result.json').read_text()):
 if f['status']!='exact':continue
 name=f'{f["file"]}-{f["hdu"]}-{f["algo"]}.fits';q=next(x for x in (hmeta if f['algo']=='HCOMPRESS_1' else pmeta) if x['file']==name)
 # hmeta in 4367 helper points to the exact official physical header reference.
 groups[(f['file'],f['hdu'])].append((name,f['algo'],q['axes'],q['tile'],q['tiles'][0]['width'],f['rawSHA'],f['sha'],q['tiles'],alt))
rows=[]
for (source,hdu),family in sorted(groups.items()):
 family.sort(key=lambda f:f[1]);first=family[0];shape=first[2];width=first[4];n=shape[0]*shape[1];rawhash=first[5];originals=[];plan=[];memo={}
 for name,algo,sh,geom,w,rh,wh,ts,directory in family:
  assert sh==shape and w==width and rh==rawhash
  b=(directory/name).read_bytes();assert sha(b)==wh
  raw=physical_decode(b,w,n);assert sha(raw)==rh
  image=np.frombuffer(raw,dtype='>i'+str(w)).reshape(sh[1],sh[0]);tx,ty=geom;gx=(sh[0]+tx-1)//tx;parts=[];pos=0
  for t in sorted(ts,key=lambda t:t['offset']):
   i=t['row'];x,y=i%gx*tx,i//gx*ty;dx,dy=min(tx,sh[0]-x),min(ty,sh[1]-y);a=image[y:y+dy,x:x+dx];off=t['offset'];z=b[off:off+t['wireBytes']]
   assert sha(a.tobytes())==t['decodedSHA'] and sha(z)==t['wireSHA'] and pos<=off
   if algo in ('GZIP_1','GZIP_2'):
    lane=gzip.decompress(z);rec=next(bytes([level]) for level in range(1,10) if gzip_wire(lane,level)==z)
   elif algo=='HCOMPRESS_1':rec=recipes[name][i]
   else:rec=b''
   alg=algo.encode();coords=struct.pack('>IIII',x,y,dx,dy);key=(alg,coords,rec)
   exact=canonical(alg,a,w,rec);assert exact==z;memo[key]=exact
   parts.append((b[pos:off],coords+bytes.fromhex(t['wireSHA'])+rec));pos=off+len(z)
  plan.append(pack(algo.encode())+pack(bytes.fromhex(wh))+pack(struct.pack('>Q',len(parts)))+b''.join(pack(a)+pack(b) for a,b in parts)+pack(b[pos:]))
  originals.append(b)
 head=pack(struct.pack('>IIBQ',*shape,width,len(family)))+pack(bytes.fromhex(rawhash))+b''.join(pack(f[0].encode()) for f in family)
 # All raw/wire digests and names preserved, no unpriced sidecars.
 bundles={'ordinary':head+pack(b'O')+b''.join(pack(b) for b in originals),'raw':head+pack(b'R')+pack(raw)+b''.join(pack(p) for p in plan)}
 for i,f in enumerate(family):bundles[f[1]]=head+pack(b'C')+pack(struct.pack('>Q',i))+pack(originals[i])+b''.join(pack(p) for j,p in enumerate(plan) if j!=i)
 costs={}
 for label,b in bundles.items():
  enc=zlib.compress(b,9);r=Reader(zlib.decompress(enc));assert r.take()==struct.pack('>IIBQ',*shape,width,len(family));rh=r.take()
  assert [r.take().decode() for f in family]==[f[0] for f in family]
  kind=r.take()
  if kind==b'O':recovered=[r.take() for f in family]
  else:
   ci=-1 if kind==b'R' else struct.unpack('>Q',r.take())[0];carrier=r.take();v=carrier if ci<0 else physical_decode(carrier,width,n);assert hashlib.sha256(v).digest()==rh
   # Memoization is safe only after all decoded carrier bytes match the same pinned identity.
   recovered=[]
   for j in range(len(family)):
    if j==ci:recovered.append(carrier);continue
    pr=Reader(r.take());alg=pr.take();dig=pr.take();nt=struct.unpack('>Q',pr.take())[0];out=bytearray()
    for _ in range(nt):
     out.extend(pr.take());m=pr.take();z=memo[(alg,m[:16],m[48:])];assert hashlib.sha256(z).digest()==m[16:48];out.extend(z)
    out.extend(pr.take());assert pr.i==len(pr.b) and hashlib.sha256(out).digest()==dig;recovered.append(bytes(out))
  assert r.i==len(r.b) and recovered==originals;costs[label]=dict(serialized=len(b),zlib=len(enc),sha=sha(enc))
 rows.append(dict(source=source,hdu=hdu,variants=len(family),raw=n*width,physical=sum(map(len,originals)),costs=costs));print(source,hdu,{k:v['zlib'] for k,v in costs.items()},file=sys.stderr,flush=True)
print(json.dumps({'rows':rows,'ordinary':sum(r['costs']['ordinary']['zlib'] for r in rows),'raw':sum(r['costs']['raw']['zlib'] for r in rows),'best':sum(min(v['zlib'] for v in r['costs'].values()) for r in rows)},separators=(',',':')))
