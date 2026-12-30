import pathlib,sys,json,hashlib,struct,collections
import pyarrow as pa
src=pathlib.Path('studies/4182/reference.py').read_text().split('root=pathlib.Path(sys.argv[1])',1)[0];exec(src)
root=pathlib.Path(sys.argv[1]);fixtures=pathlib.Path(sys.argv[2]);fit=json.loads(pathlib.Path('studies/4178/out/result.json').read_text())
tab=json.loads(pathlib.Path('studies/4180/out/result.json').read_text())['tables'];rows=json.loads(pathlib.Path('studies/4182/out/fixture-manifest.json').read_text())
def zlen(b):return len(pa.compress(b,'zstd')) if b else 0
def u(v):
 assert v>=0
 out=bytearray()
 while v>=128:out.append((v&127)|128);v>>=7
 out.append(v);return bytes(out)
def encode_layout(rows):
 b=bytearray(b'FRL1');b+=u(len(rows))
 for a in rows:
  # physical output start, original compressed length, decoded source offset,
  # count, width, block; exact original wire SHA for independent selected proof.
  for k in ('offset','wireBytes','decodedOffset','count','width','block'):b+=u(a[k])
  b+=bytes.fromhex(a['wireSHA'])
 return bytes(b)
results=[]
for t in tab:
 if not t['zimage']:continue
 file=next(q for q in fit['sources'] if q['name']==t['file']);h=file['physical'][t['hdu']];raw=(root/t['file']).read_bytes();assert sha(raw)==file['sha']
 literal=bytearray();decoded=bytearray();restored=bytearray();layout=[];pos=0
 for q in sorted(t['descriptors'],key=lambda q:q['offset']):
  off=h['data']+h['heapOffset']+q['offset'];assert off>=pos
  p=next(a for a in rows if a['kind']=='original tile' and a['name']==t['file']+'/'+str(q['row']))
  d=(fixtures/p['decoded']).read_bytes();assert sha(d)==p['decodedSHA']
  wire=comp(d,p['width'],p['block']);assert sha(wire)==p['wireSHA']==q['sha'] and wire==raw[off:off+q['size']]
  literal+=raw[pos:off];restored+=raw[pos:off]+wire
  layout.append(dict(offset=off,wireBytes=len(wire),decodedOffset=len(decoded),count=p['count'],width=p['width'],block=p['block'],wireSHA=p['wireSHA']))
  decoded+=d;pos=off+len(wire)
 literal+=raw[pos:];restored+=raw[pos:];assert restored==raw
 directory=encode_layout(layout)
 # Charge exact source identity and source/manifest association 64 raw bytes
 # in addition to models. Shared root/physical store metadata not modeled.
 origz=zlen(raw);lz=zlen(literal);dz=zlen(decoded);rz=zlen(directory)
 results.append(dict(file=t['file'],sourceSHA=sha(raw),original=len(raw),originalZstd=origz,tiles=len(layout),literal=len(literal),literalZstd=lz,decoded=len(decoded),decodedZstd=dz,layout=len(directory),layoutZstd=rz,chargedResident=lz+rz+64,chargedNew=lz+rz+64+dz,exactOriginal=True))
print(json.dumps(results,indent=2))
