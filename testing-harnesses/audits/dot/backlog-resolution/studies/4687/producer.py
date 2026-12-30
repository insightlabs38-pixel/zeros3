"""Actual LMDB named/duplicate/overflow/changed-generation producers."""
import pathlib,sys,json,hashlib,os,gzip,shutil,struct
import lmdb
root=pathlib.Path(sys.argv[1]).absolute();root.mkdir(exist_ok=True);owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';version=lmdb.__version__;rows=[]
envpath=root/'producer';envpath.mkdir(exist_ok=True);env=lmdb.open(str(envpath),max_dbs=8,map_size=64<<20,mode=0o700)
objects=env.open_db(b'objects');fixed=env.open_db(b'fixeddups',dupsort=True,dupfixed=True);variable=env.open_db(b'variabledups',dupsort=True);integer=env.open_db(b'integer',integerkey=True)
def value(i,round=0):
 n=(19+i%173) if i%7 else (8193+i%4096);at=(i*131+round*619)%(len(owner)-n);return owner[at:at+n]
with env.begin(write=True) as t:
 for i in range(2048):t.put(f'obj/{i:06d}'.encode(),value(i),db=objects)
 for i in range(64):t.put(f'main/{i:04d}'.encode(),owner[i*17:i*17+31])
 for k in range(8):
  for j in range(320):t.put(f'hot/{k:02d}'.encode(),struct.pack('>QQ',j,k),db=fixed)
 for k in range(128):
  for j in range(9):t.put(f'var/{k:03d}'.encode(),bytes([j])+owner[k*13:k*13+3+j*7],db=variable)
 for i in range(256):t.put(struct.pack('<I',i*65537),owner[i*23:i*23+29],db=integer)
old=env.begin();prior=old.get(b'obj/000000',db=objects)
with env.begin(write=True) as t:
 for i in range(0,2048,5):t.delete(f'obj/{i:06d}'.encode(),db=objects)
 for i in range(1,2048,9):t.put(f'obj/{i:06d}'.encode(),value(i,1),db=objects)
 for j in range(0,320,3):t.delete(b'hot/00',struct.pack('>QQ',j,0),db=fixed)
assert old.get(b'obj/000000',db=objects)==prior
old.abort()
with env.begin(write=True) as t:
 for i in range(2048,2208):t.put(f'obj/{i:06d}'.encode(),value(i,2),db=objects)
 for j in range(320,400):t.put(b'hot/07',struct.pack('>QQ',j,7),db=fixed)
env.sync()
def digestdb(e,name,db):
 h=hashlib.sha256();count=0;logical=0
 with e.begin(db=db) as t:
  for k,v in t.cursor():
   h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);count+=1;logical+=len(k)+len(v)
 return dict(name=name,count=count,logicalBytes=logical,sha=h.hexdigest())
for compact in (False,True):
 dest=root/('compact' if compact else 'ordinary');dest.mkdir(exist_ok=True)
 env.copy(str(dest),compact=compact);p=dest/'data.mdb';raw=p.read_bytes();r=lmdb.open(str(dest),readonly=True,lock=False,max_dbs=8)
 refs=[digestdb(r,'main',None)]
 for name in ('objects','fixeddups','variabledups','integer'):refs.append(digestdb(r,name,r.open_db(name.encode(),create=False)))
 info=r.info();stat=r.stat();r.close();archive=dest/'data.mdb.gz';archive.write_bytes(gzip.compress(raw,compresslevel=4,mtime=0));rows.append(dict(version=version,engine=list(lmdb.version()),profile=dest.name,file=dest.name+'/data.mdb',sha=sha(raw),bytes=len(raw),gzipSHA=sha(archive.read_bytes()),gzipBytes=archive.stat().st_size,info=info,stat=stat,dbs=refs,oldReaderConfirmed=True))
env.close();print(json.dumps(dict(rows=rows),separators=(',',':')))
