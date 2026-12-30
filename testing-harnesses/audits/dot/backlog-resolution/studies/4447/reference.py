"""Independent AEC grammar within actual HDF5 SZIP chunks; whole-byte restoration."""
import hashlib,json,pathlib,sys,math,collections
import numpy as np
root=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest()
s=pathlib.Path('studies/4409/reference.py').read_text();exec(s[s.index('class Bits:'):s.index('def decode(')])
s=pathlib.Path('studies/4416/reference.py').read_text();exec(s[s.index('def geometry('):s.index('rows=[]\nfor q in')])
rows=[];allc=0
for q in json.load(open('studies/4446/out/result.json'))['rows']:
 b=(root/q['file']).read_bytes();assert sha(b)==q['fileSHA'];opts,block,bits,line=q['params'];rsi=(line+block-1)//block;padline=rsi*block;pp=bool(opts&32);assert bits in (8,16,32,64);width=8 if bits>=32 else bits;stride=width//8;flags=8 if pp else 0;lsb=bool(opts&8);assert lsb!=bool(opts&16);dtype=np.dtype(('<' if lsb else '>')+'u'+str(stride));chunks=[]
 for c in q['chunks']:
  wire=b[c['offset']:c['offset']+c['wireBytes']];assert sha(wire)==c['wireSHA']
  if c['mask']&1:assert sha(wire)==c['rawSHA'];chunks.append(dict(row=c['row'],col=c['col'],stored=True));continue
  logical=c['rawBytes']//stride;count=math.ceil(logical/line)*padline
  x,recipe=decode(wire[4:],width,block,rsi,count,flags)
  assert len(x)==count and encode(x,recipe,width,block,rsi,flags)==wire[4:]
  codes=[];padding=0
  for a in range(0,count,padline):
   n=min(line,logical-len(codes));seq=x[a:a+n];codes.extend(seq);tail=x[a+n:a+padline];padding+=len(tail);assert all(v==(seq[-1] if pp else 0) for v in tail)
  assert len(codes)==logical
  raw=np.asarray(codes,dtype=dtype).tobytes()
  if bits>=32:raw=np.frombuffer(raw,dtype=np.uint8).reshape(bits//8,-1).T.copy().tobytes()
  assert sha(raw)==c['rawSHA'],(q['file'],c['row'],c['col'],width,block,rsi,flags)
  canon,rr=canonical(x,width,block,rsi,flags);canonicalExact=canon==wire[4:];overrides=[[i,*a] for i,(a,b) in enumerate(zip(recipe,rr)) if a!=b] if len(recipe)==len(rr) else None
  if overrides is not None:
   replay=[list(v) for v in rr]
   for i,*v in overrides:replay[i]=v
   assert encode(x,replay,width,block,rsi,flags)==wire[4:]
  chunks.append(dict(row=c['row'],col=c['col'],stored=False,width=width,block=block,rsi=rsi,flags=flags,count=count,padding=padding,codeSHA=sha(np.asarray(x,dtype='>u4').tobytes()),wireSHA=sha(wire[4:]),recipe=len(recipe),canonicalExact=canonicalExact,canonicalBytes=len(canon),canonicalSHA=sha(canon),exactRecipe=recipe,canonicalRecipe=rr,overrides=overrides,modes=dict(collections.Counter(f'{z[0]}/{z[1]}' for z in recipe))))
  allc+=1
 rows.append(dict(file=q['file'],chunks=chunks));print(q['file'],len(chunks),file=sys.stderr,flush=True)
print(json.dumps(dict(rows=rows,codedChunks=allc,paddedCodes=sum(c.get('count',0) for q in rows for c in q['chunks']),padding=sum(c.get('padding',0) for q in rows for c in q['chunks'])),separators=(',',':')))
