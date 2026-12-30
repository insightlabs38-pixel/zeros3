import hashlib,json,math,pathlib,struct,sys,zlib
small,large=map(pathlib.Path,sys.argv[1:3]);r=json.loads(pathlib.Path('studies/4218/out/result.json').read_text())+json.loads(pathlib.Path('studies/4219/out/result.json').read_text())
def sha(b):return hashlib.sha256(b).digest()
def overlap(center,half,k,q):
 d,x,y,z=k;side=math.ldexp(2*half,-d)
 return all(center[i]-half+v*side<=q['max'][i] and center[i]-half+(v+1)*side>=q['min'][i] for i,v in enumerate((x,y,z)))
out=[]
for f in r:
 p=(large if f['file'].startswith('autzen-') else small)/f['file'];raw=p.read_bytes();h=sha(raw);assert h.hex()==f['sourceSHA']
 ns={}
 for page in f['pages']:
  o,n=page['offset'],page['size'];assert sha(raw[o:o+n]).hex()==page['sha']
  for e in page['entries']:
   if e['points']>=0:ns[tuple(e['key'])]=e
 assert len(ns)==f['allNodes']
 fixed=bytearray(b'CPI1');fixed+=h;fixed+=struct.pack('<Q5dQQI',len(raw),*f['center'],f['half'],f['spacing'],f['rootOffset'],f['rootSize'],len(ns))
 enc=bytearray(fixed)
 for k,e in sorted(ns.items()):
  o,n,c=e['offset'],e['size'],e['points'];d=sha(raw[o:o+n]) if c else bytes(32)
  enc+=struct.pack('<4iQii',*k,o,n,c)+d
 plain=bytes(enc);coded=zlib.compress(plain,6);actual=zlib.decompress(coded);assert actual==plain
 # Exact independent checked directory and trusted complete digest.
 dh=sha(actual);assert actual[:4]==b'CPI1' and actual[4:36]==h
 hdr=struct.unpack_from('<Q5dQQI',actual,36);assert hdr[0]==len(raw) and hdr[-1]==len(ns)
 base=36+struct.calcsize('<Q5dQQI');assert len(actual)==base+64*len(ns)
 desc={}
 for off in range(base,len(actual),64):
  t=struct.unpack_from('<4iQii',actual,off);k=t[:4];o,n,c=t[4:];assert k not in desc and o+n<=len(raw);d=actual[off+32:off+64]
  assert ns[k]['offset']==o and ns[k]['size']==n and ns[k]['points']==c
  assert d==(sha(raw[o:o+n]) if c else bytes(32));desc[k]=(o,n,c,d)
 # Verify each selected byte range against stored expected per-chunk digest.
 # Directory commitment plus trusted source commitment is an explicit
 # prerequisite; arbitrary same-file claims by an untrusted builder do not prove this relation.
 qrows=[]
 for q in f['queries']:
  if q['mode']=='level':selected=[(k,e) for k,e in desc.items() if k[0]==q['level']]
  else:selected=[(k,e) for k,e in desc.items() if overlap(f['center'],f['half'],k,q)]
  assert len(selected)==q['selectedNodes']
  n=0;c=0
  for k,(o,s,pc,d) in selected:
   if pc:assert sha(raw[o:o+s])==d;n+=s;c+=1
  assert n==q['compressedBytes'] and c==q['selectedChunks']
  qrows.append(dict(mode=q['mode'],chunks=c,selectedBytes=n,oldFreshProofBytes=len(raw)+n,indexFreshBytes=len(coded)+n))
 out.append(dict(file=f['file'],fullSource=len(raw),nodes=len(ns),sourceSHA=h.hex(),directoryPlain=len(plain),directoryCompressed=len(coded),directorySHA=dh.hex(),compressedSHA=sha(coded).hex(),queries=len(qrows),querySelectedBytes=sum(a['selectedBytes'] for a in qrows),oldSeparateOpenBytes=sum(a['oldFreshProofBytes'] for a in qrows),indexedSeparateOpenBytes=sum(a['indexFreshBytes'] for a in qrows),oldOneOpenBytes=len(raw)+sum(a['selectedBytes'] for a in qrows),indexedOneOpenBytes=len(coded)+sum(a['selectedBytes'] for a in qrows),buildSeparateProofAndChunks=len(raw)+sum(x['size'] for x in ns.values() if x['points']>0),buildSingleSequentialLowerBound=len(raw),qrows=qrows))
print(json.dumps(out,separators=(',',':')))
