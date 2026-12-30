"""Create three true transaction-bound LMDB copy snapshots with retained old reader."""
import pathlib,sys,hashlib,struct,json,lmdb
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);src=root/'live';src.mkdir(exist_ok=True);owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';e=lmdb.open(str(src),map_size=64<<20,max_dbs=4);db=e.open_db(b'objects');rows=[]
def value(i,j=0):
 n=(32+i%250) if i%17 else 8192+i%4096;at=(i*131+j*9187)%(len(owner)-n);return owner[at:at+n]
def snap(label):
 dst=root/label;dst.mkdir(exist_ok=True);e.copy(str(dst));z=(dst/'data.mdb').read_bytes();r=lmdb.open(str(dst),readonly=True,lock=False,max_dbs=4);d=r.open_db(b'objects',create=False);h=hashlib.sha256();n=logical=0
 with r.begin(db=d) as t:
  for k,v in t.cursor():h.update(struct.pack('<QQ',len(k),len(v)));h.update(k);h.update(v);n+=1;logical+=len(k)+len(v)
 rows.append(dict(label=label,sha=sha(z),bytes=len(z),tx=r.info()['last_txnid'],count=n,logical=logical,logicalSHA=h.hexdigest()));r.close()
with e.begin(write=True) as t:
 for i in range(4096):t.put(f'k/{i:06}'.encode(),value(i),db=db)
snap('base');old=e.begin();oldkey=old.get(b'k/000000',db=db)
with e.begin(write=True) as t:
 for i in range(0,4096,127):t.put(f'k/{i:06}'.encode(),value(i,1),db=db)
 for i in range(4096,4112):t.put(f'k/{i:06}'.encode(),value(i),db=db)
snap('pinned');assert old.get(b'k/000000',db=db)==oldkey
old.abort()
with e.begin(write=True) as t:
 for i in range(0,4096,131):t.delete(f'k/{i:06}'.encode(),db=db)
 for i in range(0,4096,149):t.put(f'k/{i:06}'.encode(),value(i,2),db=db)
snap('released');e.close()
print(json.dumps(dict(engine=lmdb.version(),oldReaderConfirmed=True,snapshots=rows),separators=(',',':')))
