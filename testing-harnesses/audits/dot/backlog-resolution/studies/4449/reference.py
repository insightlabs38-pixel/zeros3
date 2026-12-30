"""Compare exact legacy SZIP receipt representations against canonical body."""
import pathlib,sys,json,hashlib,math,zlib,collections,struct,numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('def decode(')])
s=pathlib.Path('studies/4416/reference.py').read_text();exec(s[s.index('def geometry('):s.index('rows=[]\nfor q in')])
rows=[]
for q in json.load(open('studies/4446/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];opts,block,bits,line=q['params'];rsi=(line+block-1)//block;width=8;flags=8;assert bits==32
 for c in q['chunks']:
  old=b[c['offset']+4:c['offset']+c['wireBytes']];count=math.ceil(c['rawBytes']/line)*rsi*block;x,recipe=decode(old,width,block,rsi,count,flags);new,rec=canonical(x,width,block,rsi,flags);assert len(old)==len(new)
  xor=bytes(a^b for a,b in zip(old,new));diff=[(i,v) for i,v in enumerate(xor) if v]
  # Independent canonical bytes plus sparse xor records or compressed residual.
  packed=b''.join(struct.pack('>HB',i,v) for i,v in diff);v=bytearray(new)
  for i,a in diff:v[i]^=a
  assert bytes(v)==old
  dx=zlib.compress(xor);assert bytes(a^b for a,b in zip(new,zlib.decompress(dx)))==old
  sr=bytes(a+1 for t in recipe for a in t);assert encode(x,recipe,width,block,rsi,flags)==old
  ovs=[[i,*a] for i,(a,b) in enumerate(zip(recipe,rec)) if a!=b];assert len(recipe)==len(rec);ovbytes=b''.join(struct.pack('>HBBB',i,a+1,b+1,c+1) for i,a,b,c in ovs)
  rr=[list(a) for a in rec]
  for i,*a in ovs:rr[i]=a
  assert encode(x,rr,width,block,rsi,flags)==old
  rows.append(dict(row=c['row'],col=c['col'],originalBytes=len(old),originalSHA=sha(old),canonicalSHA=sha(new),xorChanged=len(diff),sparseXORBytes=len(packed),zlibXORBytes=len(dx),zlibRecipeBytes=len(zlib.compress(sr)),zlibOverrideBytes=len(zlib.compress(ovbytes)),xorHex=dx.hex(),canonicalBytes=len(new)))
print(json.dumps(rows,separators=(',',':')))
