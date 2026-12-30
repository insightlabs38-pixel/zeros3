"""Actual compressed LevelDB manifest edits through overlapping compact generations."""
import pathlib,sys,hashlib,struct,json,plyvel
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);p=root/'live';owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
db=plyvel.DB(str(p),create_if_missing=True,write_buffer_size=4<<20,compression='snappy');rows=[]
def val(i,j):
 n=180+(i%111) if i%9 else 7000+i%4096;at=(i*97+j*71321)%(len(owner)-n);return owner[at:at+n]
def capture(label):
 a=root/label;a.mkdir(exist_ok=True);files=[]
 for f in sorted(p.iterdir()):
  if f.name=='CURRENT' or f.name.startswith('MANIFEST-') or f.suffix in ('.ldb','.sst') or f.suffix=='.log' and f.stem.isdigit():
   data=f.read_bytes();(a/f.name).write_bytes(data);files.append(dict(name=f.name,bytes=len(data),sha=sha(data)))
 for f in files:assert sha((p/f['name']).read_bytes())==f['sha']
 h=hashlib.sha256();n=logical=0
 for k,v in db:h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);n+=1;logical+=len(k)+len(v)
 rows.append(dict(profile=label,files=files,count=n,logicalBytes=logical,logicalSHA=h.hexdigest(),sstables=db.get_property(b'leveldb.sstables').decode()))
for j in range(5):
 with db.write_batch(sync=True) as b:
  for i in range(512):
   k=f'key/{i:05}'.encode()
   if (i+j)%7==0:b.delete(k)
   else:b.put(k,val(i,j))
 db.compact_range()
 if j in (0,2,4):capture(f'compact-{j}')
with db.write_batch(sync=True) as b:
 for i in range(0,512,3):b.put(f'key/{i:05}'.encode(),val(i,5))
 b.put(b'unflushed/large',owner[500000:610000]);b.delete(b'key/00001')
capture('mixed');db.compact_range();db.compact_range();capture('converged');db.close();print(json.dumps(dict(engine=plyvel.__leveldb_version__,rows=rows),separators=(',',':')))
