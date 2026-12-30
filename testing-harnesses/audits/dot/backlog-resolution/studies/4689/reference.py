"""Actual read-only logical DB reference, keyed canonical content separate from physical DB catalog."""
import pathlib,sys,json,hashlib,struct
import lmdb
base=pathlib.Path(sys.argv[1]);sha=lambda b:hashlib.sha256(b).hexdigest();sources=[('old-ordinary',base/'zs-lmdb4687-1.7.5/ordinary'),('old-compact',base/'zs-lmdb4687-1.7.5/compact'),('new-ordinary',base/'zs-lmdb4687-3.0.0/ordinary'),('new-source-old-compact',base/'zs-lmdb4688-old-compact')];names=('objects','fixeddups','variabledups','integer');rows=[]
for profile,path in sources:
 z=(path/'data.mdb').read_bytes();e=lmdb.open(str(path),readonly=True,lock=False,max_dbs=8);dbs=[];catalog=[]
 for name in ('main',)+names:
  h=hashlib.sha256();count=logical=0;db=None if name=='main' else e.open_db(name.encode(),create=False)
  with e.begin(db=db) as t:
   stats=t.stat()
   for k,v in t.cursor():
    if name=='main' and k in {n.encode() for n in names}:catalog.append(dict(name=k.decode(),bytes=len(v),sha=sha(v)));continue
    h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);count+=1;logical+=len(k)+len(v)
  dbs.append(dict(name=name,count=count,logicalBytes=logical,sha=h.hexdigest(),stats=stats))
 rows.append(dict(profile=profile,sourceSHA=sha(z),bytes=len(z),info=e.info(),dbs=dbs,catalog=catalog));e.close()
logical=lambda r:[{k:v for k,v in x.items() if k!='stats'} for x in r['dbs']]
assert all(logical(r)==logical(rows[0]) for r in rows)
print(json.dumps(dict(binding=lmdb.__version__,engine=list(lmdb.version()),rows=rows),separators=(',',':')))
