import sys,pathlib,hashlib,struct,json,random,lmdb
root=pathlib.Path(sys.argv[1]);z=(root/'data.mdb').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();e=lmdb.open(str(root),readonly=True,lock=False,max_dbs=8);rows=[]
for name in (None,b'reverse',b'main',b'reverse-dupes',b'intdupes'):
 db=None if name is None else e.open_db(name,create=False)
 with e.begin(db=db) as t:
  allrows=[(k,v) for k,v in t.cursor() if name is not None or k==b'primary'];keys=list(dict.fromkeys(k for k,v in allrows));assert name not in (b'reverse',b'reverse-dupes') or keys==sorted(keys,key=lambda k:k[::-1])
  if name==b'intdupes':
   for k in keys:assert [struct.unpack('<I',v)[0] for q,v in allrows if q==k]==[1,2,4,256,65536,0xffffffff]
  rng=random.Random(4698);chosen=rng.sample(keys,min(128,len(keys)))+[b'missing-key',b'\xffnot-present']
  pts=[]
  for k in chosen:
   c=t.cursor();found=c.set_key(k);vs=[]
   if found:vs=list(c.iternext_dup()) if name in (b'reverse-dupes',b'intdupes') else [c.value()]
   h=hashlib.sha256()
   for v in vs:h.update(struct.pack('<Q',len(v)));h.update(v)
   pts.append(dict(key=k.hex(),found=found,count=len(vs),sha=h.hexdigest()))
  h=hashlib.sha256()
  for k,v in allrows:h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v)
  rows.append(dict(name=name.decode() if name else '',entries=len(allrows),orderedSHA=h.hexdigest(),points=pts))
e.close();print(json.dumps(dict(sourceSHA=sha(z),sourceBytes=len(z),rows=rows),separators=(',',':')))
