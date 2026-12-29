import ctypes as C,pathlib,sys,os,hashlib,subprocess,json,struct,zlib,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-android-sparse3535';libdir=d/'root/usr/lib/x86_64-linux-gnu/android'
for lib in ('liblog.so.0','libbase.so.0'):C.CDLL(str(libdir/lib),mode=C.RTLD_GLOBAL)
l=C.CDLL(str(libdir/'libsparse.so.0'));l.sparse_file_import.argtypes=[C.c_int,C.c_bool,C.c_bool];l.sparse_file_import.restype=C.c_void_p;l.sparse_file_destroy.argtypes=[C.c_void_p];l.sparse_file_destroy.restype=None
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
def strict(p):
 with p.open('rb')as f:
  s=l.sparse_file_import(f.fileno(),True,True)
  if s:l.sparse_file_destroy(s)
  return bool(s)
rows=[]
for r in json.load(open(pathlib.Path(__file__).parent.parent/'3535/out/result.json')):
 p=d/(r['name']+'-a.simg');b=bytearray(p.read_bytes());h=struct.unpack_from('<I4H4I',b);magic,major,minor,fh,ch,block,total,count,hcrc=h;assert magic==0xed26ff3a and major==1 and block==r['block'] and total*block==r['logical'] and fh==28 and ch==12 and hcrc==0
 off=fh;logical=0;crc=old=0;hash=hashlib.sha256();counts={};stored=None;chunks=[]
 for i in range(count):
  k,res,n,sz=struct.unpack_from('<2H2I',b,off);assert res==0 and sz>=ch and off+sz<=len(b);data=b[off+ch:off+sz];length=n*block;counts[hex(k)]=counts.get(hex(k),0)+1
  if k==0xcac1:assert len(data)==length;crc=zlib.crc32(data,crc);old=zlib.crc32(data,old);hash.update(data)
  elif k in (0xcac2,0xcac3):
   assert len(data)==(4 if k==0xcac2 else 0);pat=bytes(data) if k==0xcac2 else bytes(4);buf=pat*(min(length,1<<20)//4)
   for j in range(0,length,len(buf)):part=buf[:min(length-j,len(buf))];crc=zlib.crc32(part,crc);hash.update(part)
   if k==0xcac2:old=zlib.crc32(pat*(block//4),old)
  elif k==0xcac4:
   assert n==0 and len(data)==4 and i==count-1;stored=struct.unpack('<I',data)[0];assert stored==old and stored!=crc;struct.pack_into('<I',b,off+ch,crc)
  else:raise AssertionError(k)
  chunks.append(dict(kind=hex(k),logical_offset=logical,logical_bytes=length,wire_offset=off+ch,wire_bytes=len(data)));off+=sz;logical+=length
 assert off==len(b)and logical==r['logical']and hash.hexdigest()==r['raw_sha']
 correction=None
 if stored is not None:
  assert not strict(p);q=d/(r['name']+'-strict-fixture.simg');q.write_bytes(b);assert strict(q);correction=sha(q)
  with tempfile.TemporaryDirectory(dir=d)as td:
   out=pathlib.Path(td)/'expanded';subprocess.run([str(d/'root/usr/bin/simg2img'),str(q),str(out)],env=dict(os.environ,LD_LIBRARY_PATH=str(libdir)),check=True);assert sha(out)==r['raw_sha']
 rows.append(dict(name=r['name'],counts=counts,logical=logical,raw_sha=r['raw_sha'],wire_sha=r['wire_sha'],wire_crc=stored,expanded_crc=crc,legacy_one_block_fill_no_hole_crc=old,strict_fixture_sha=correction,spans=chunks))
print(json.dumps(rows,indent=2))
