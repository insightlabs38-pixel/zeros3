"""Real LevelDB 1.22 source states, stable at explicit quiescent application checkpoints."""
import pathlib,sys,hashlib,struct,json,shutil,plyvel
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);p=root/'live';owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
db=plyvel.DB(str(p),create_if_missing=True,write_buffer_size=8<<20,compression=None);rows=[]
def val(i,j=0):
 n=23+i%127 if i%13 else 8000+i%9000;at=(i*193+j*71321)%(len(owner)-n);return owner[at:at+n]
def capture(label):
 a=root/label;a.mkdir(exist_ok=True);files=[]
 for f in sorted(p.iterdir()):
  if f.name=='CURRENT' or f.name.startswith('MANIFEST-') or f.suffix in ('.ldb','.sst') or f.suffix=='.log' and f.stem.isdigit():
   data=f.read_bytes();(a/f.name).write_bytes(data);files.append(dict(name=f.name,bytes=len(data),sha=sha(data)))
 # Check stable source identities without opening archive.
 for f in files:assert sha((p/f['name']).read_bytes())==f['sha']
 h=hashlib.sha256();n=logical=0
 for k,v in db:
  h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);n+=1;logical+=len(k)+len(v)
 rows.append(dict(profile=label,files=files,count=n,logicalBytes=logical,logicalSHA=h.hexdigest(),sstables=db.get_property(b'leveldb.sstables').decode()))
with db.write_batch(sync=True) as b:
 for i in range(640):b.put(f'key/{i:05}'.encode(),val(i))
capture('wal-only')
db.compact_range();capture('compacted')
with db.write_batch(sync=True) as b:
 for i in range(0,640,11):b.delete(f'key/{i:05}'.encode())
 for i in range(1,640,9):b.put(f'key/{i:05}'.encode(),val(i,1))
 for i in range(640,704):b.put(f'key/{i:05}'.encode(),val(i,2))
 b.put(b'large/fragmented',owner[300000:460000]);b.put(b'empty',b'')
capture('mixed')
db.compact_range();capture('final-compact')
db.close();print(json.dumps(dict(engine=plyvel.__leveldb_version__,rows=rows),separators=(',',':')))
