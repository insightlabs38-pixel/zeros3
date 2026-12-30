"""Large actual LMDB ordinary snapshot from immutable DF235 source bytes."""
import sys,pathlib,hashlib,struct,json,gzip
import lmdb
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
p=root/'source';p.mkdir(exist_ok=True);env=lmdb.open(str(p),map_size=128<<20,max_dbs=4);db=env.open_db(b'objects')
with env.begin(write=True) as t:
 for i,n in enumerate([1,4095,8192,1<<20,2<<20,4<<20,8<<20,16<<20]):
  start=(i*73129)%len(owner);data=(owner[start:]+owner)*((n//len(owner))+2);t.put(f'obj/{i:04}'.encode(),data[:n],db=db)
 for i in range(4096):t.put(f'small/{i:04}'.encode(),owner[i*31:i*31+43],db=db)
env.sync();env.close()
e=lmdb.open(str(p),readonly=True,lock=False,max_dbs=4);db=e.open_db(b'objects',create=False);h=hashlib.sha256();count=logical=0
with e.begin(db=db) as t:
 for k,v in t.cursor():h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);count+=1;logical+=len(k)+len(v)
info=e.info();e.close()
f=p/'data.mdb';with_gz=root/'source.gz'
with f.open('rb') as src,with_gz.open('wb') as dst,gzip.GzipFile(filename='',mode='wb',fileobj=dst,mtime=0,compresslevel=4) as gz:
 while (b:=src.read(1<<20)):gz.write(b)
def digest(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  while (b:=f.read(1<<20)):h.update(b)
 return h.hexdigest()
print(json.dumps(dict(engine=lmdb.version(),sourceBytes=f.stat().st_size,sourceSHA=digest(f),gzipBytes=with_gz.stat().st_size,gzipSHA=digest(with_gz),count=count,logicalBytes=logical,logicalSHA=h.hexdigest(),info=info),separators=(',',':')))
