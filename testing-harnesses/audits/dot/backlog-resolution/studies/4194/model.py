import pathlib,sys,json,hashlib,collections,gzip,zlib,pyarrow as pa,numpy as np
exec(pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0])
root=pathlib.Path(sys.argv[1]);rows=json.loads(pathlib.Path('studies/4186/out/result.json').read_text())
def z(b):return len(pa.compress(b,'zstd')) if b else 0
def u(n):
 assert n>=0;out=bytearray()
 while n>=128:out.append((n&127)|128);n>>=7
 out.append(n);return bytes(out)
def gz(b,level):
 c=zlib.compressobj(level,zlib.DEFLATED,31);return c.compress(b)+c.flush()
by=collections.defaultdict(list)
for f in rows:by[f['original'],f['hdu']].append(f)
results=[]
for key,fs in sorted(by.items()):
 assert len(fs)==3;resident={};slices={};layoutBytes=0;literalBytes=0;originalZstd=0;wholeBytes=0;files=[]
 for f in fs:
  b=(root/f['name']).read_bytes();assert sha(b)==f['outputSHA'];w=f['bitpix']//8;literal=bytearray();layout=bytearray(b'FRM1');layout+=u(len(f['tileRows']));pos=0;rebuilt=bytearray();originalZstd+=z(b);wholeBytes+=len(b)
  for r in sorted(f['tileRows'],key=lambda t:t['offset']):
   off,n=r['offset'],r['wireBytes'];assert off>=pos;wire=b[off:off+n];assert sha(wire)==r['wireSHA'];count=r['pixelCount'];level=0
   if f['algo']=='RICE_1':raw=uncomp(wire,w,32,count);again=comp(raw,w,32)
   else:
    q=gzip.decompress(wire)
    raw=np.frombuffer(q,dtype='u1').reshape(w,count).T.copy().tobytes() if f['algo']=='GZIP_2' else q
    for k in range(1,10):
     if gz(q,k)==wire:level=k;break
    assert level;again=gz(q,level)
   assert again==wire and sha(raw)==r['decodedSHA']
   tile=r['row'];h=sha(raw)
   if tile in slices:assert slices[tile]==h
   else:slices[tile]=h
   if h in resident:assert resident[h]==raw
   else:resident[h]=raw
   literal+=b[pos:off];rebuilt+=b[pos:off]+again;pos=off+n
   for val in (off,n,tile,count,w,{'RICE_1':1,'GZIP_1':2,'GZIP_2':3}[f['algo']],level):layout+=u(val)
   layout+=bytes.fromhex(r['wireSHA'])
  literal+=b[pos:];rebuilt+=b[pos:];assert rebuilt==b
  l=z(literal);r=z(layout);literalBytes+=l;layoutBytes+=r;files.append(dict(algo=f['algo'],originalZstd=z(b),literalZstd=l,layoutZstd=r))
 # Unique decoded tiles plus explicit physical ordinal dictionary. Charge
 # 32-byte semantic source identity per tile occurrence in dictionary.
 # This is a model of an existing source, not a native zero-copy claim.
 source=b''.join(resident[h] for h in sorted(resident));directory=b''.join(bytes.fromhex(slices[i]) for i in range(len(slices)))
 sourceCost=z(source)+z(directory);recipe=literalBytes+layoutBytes+64*3
 results.append(dict(file=key[0],hdu=key[1],tiles=len(slices),uniqueDecodedTiles=len(resident),wholeBytes=wholeBytes,originalZstd=originalZstd,rawUniqueBytes=len(source),rawZstd=z(source),directoryZstd=z(directory),literalZstd=literalBytes,recipeZstd=layoutBytes,chargedResident=recipe,chargedNew=recipe+sourceCost,files=files))
print(json.dumps(results,indent=2))
