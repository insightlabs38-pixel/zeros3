"""Real LMDB reverse-key and named ordinary/duplicate catalog controls."""
import lmdb,sys,pathlib,hashlib,struct,json,random,gzip
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);e=lmdb.open(str(root),map_size=32<<20,max_dbs=8);db=e.open_db(b'reverse',reverse_key=True);d2=e.open_db(b'main');d3=e.open_db(b'reverse-dupes',reverse_key=True,dupsort=True);d4=e.open_db(b'intdupes',dupsort=True,dupfixed=True,integerdup=True)
rng=random.Random(4698);keys=set()
while len(keys)<1200:keys.add(rng.randbytes(rng.randrange(1,32)))
keys=sorted(keys|{b'x',b'ax',b'bx',b'xx',b'\0x',b'\xffx'})
with e.begin(write=True) as t:
 for i,k in enumerate(keys):
  t.put(k,hashlib.sha256(k).digest(),db=db)
  if i%13==0:
   for j in range(6):t.put(k,bytes([j])+hashlib.sha256(k+bytes([j])).digest(),db=d3)
 for i in range(256):t.put(f'named/{i}'.encode(),struct.pack('<Q',i),db=d2)
 for i in range(12):
  for j in (1,256,65536,0xffffffff,2,4):t.put(bytes([i+1]),struct.pack('<I',j),db=d4)
 t.put(b'primary',b'independent main database')
e.sync();e.close()
z=(root/'data.mdb').read_bytes();sha=lambda b:hashlib.sha256(b).hexdigest();print(json.dumps(dict(sourceSHA=sha(z),sourceBytes=len(z),gzipSHA=sha(gzip.compress(z,mtime=0,compresslevel=4)),engine=lmdb.version()),separators=(',',':')))
