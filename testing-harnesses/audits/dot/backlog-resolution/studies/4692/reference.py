"""Actual LMDB externally selected point and duplicate range oracle."""
import pathlib,sys,json,hashlib,random,struct
import lmdb
base=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();sources=json.load(open('studies/4689/out/archives.json'));rows=[]
for s in sources:
 p=base/s['path'];assert sha(p.read_bytes())==s['sourceSHA'];e=lmdb.open(str(p.parent),readonly=True,lock=False,max_dbs=8);dbs=[]
 for name in ('main','objects','fixeddups','variabledups','integer'):
  db=None if name=='main' else e.open_db(name.encode(),create=False);rng=random.Random(4692)
  with e.begin(db=db) as t:
   c=t.cursor();keys=sorted(set(k for k,v in c if name!='main' or k.startswith(b'main/')));chosen=rng.sample(keys,min(32,len(keys)))
   if name=='integer':chosen+=[struct.pack('<I',x) for x in (0,65537,0xffffffff,123456)]
   else:chosen+=[b'not-present',b'\xffnot-present']
   points=[]
   for key in chosen:
    cur=t.cursor();found=cur.set_key(key);values=[]
    if found:
     if name in ('fixeddups','variabledups'):
      values=[bytes(v) for v in cur.iternext_dup()]
     else:values=[cur.value()]
    h=hashlib.sha256()
    for v in values:h.update(struct.pack('<Q',len(v)));h.update(v)
    indices=sorted({0,len(values)//2,len(values)-1}) if values else []
    points.append(dict(key=key.hex(),found=found,valueCount=len(values),valueDigest=h.hexdigest(),values=[dict(index=i,bytes=len(values[i]),sha=sha(values[i]),ranges=[dict(offset=off,bytes=n,sha=sha(values[i][off:off+n])) for off,n in [(0,min(73,len(values[i]))),(len(values[i])//2,min(73,len(values[i])-len(values[i])//2)),(len(values[i]),0)]]) for i in indices]))
   dbs.append(dict(name=name,points=points))
 e.close();rows.append(dict(profile=s['profile'],sourceSHA=s['sourceSHA'],dbs=dbs))
print(json.dumps(dict(rows=rows),separators=(',',':')))
