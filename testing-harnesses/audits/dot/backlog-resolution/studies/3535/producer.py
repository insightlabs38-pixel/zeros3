import ctypes as C,pathlib,sys,os,hashlib,subprocess,json,struct,zlib,tempfile,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-android-sparse3535';libdir=d/'root/usr/lib/x86_64-linux-gnu/android';tool=d/'root/usr/bin';env=dict(os.environ,LD_LIBRARY_PATH=str(libdir))
for lib in ('liblog.so.0','libbase.so.0'):C.CDLL(str(libdir/lib),mode=C.RTLD_GLOBAL)
l=C.CDLL(str(libdir/'libsparse.so.0'))
l.sparse_file_new.argtypes=[C.c_uint,C.c_int64];l.sparse_file_new.restype=C.c_void_p
l.sparse_file_read.argtypes=[C.c_void_p,C.c_int,C.c_int,C.c_bool];l.sparse_file_read.restype=C.c_int
l.sparse_file_write.argtypes=[C.c_void_p,C.c_int,C.c_bool,C.c_bool,C.c_bool];l.sparse_file_write.restype=C.c_int
l.sparse_file_destroy.argtypes=[C.c_void_p];l.sparse_file_destroy.restype=None
l.sparse_file_import.argtypes=[C.c_int,C.c_bool,C.c_bool];l.sparse_file_import.restype=C.c_void_p
sha=lambda p:hashlib.file_digest(p.open('rb'),'sha256').hexdigest()
mixed=d/'mixed.raw'
with mixed.open('wb') as f:
 f.truncate(16<<20);f.seek(4096);f.write(hashlib.shake_256(b'zeros3 actual Android sparse format').digest(8192));f.seek(2<<20);f.write(b'\x12\x34\x56\x78'*(1<<18));f.seek(8<<20);f.write(bytes(4096));f.seek((16<<20)-8192);f.write(hashlib.shake_256(b'last source').digest(4096))
sparse=base/'zs-erofs3448/hybrid3495-holdout/large-sparse.bin';erofs=base/'zs-erofs3448/hybrid3495-original-a.img'
rows=[]
for name,src,block,mode,crc in [('mixed-fill',mixed,4096,0,False),('mixed-hole',mixed,4096,2,False),('mixed-crc',mixed,4096,2,True),('mixed-8k-crc',mixed,8192,2,True),('sparse64-crc',sparse,4096,2,True),('erofs-crc',erofs,4096,0,True)]:
 assert src.stat().st_size%block==0
 outputs=[]
 for run in ('a','b'):
  p=d/(name+'-'+run+'.simg')
  if not crc:subprocess.run([str(tool/'img2simg')]+(['-s'] if mode==2 else [])+[str(src),str(p),str(block)],env=env,check=True)
  else:
   with src.open('rb') as f,p.open('wb') as out:
    s=l.sparse_file_new(block,src.stat().st_size);assert s
    try:assert l.sparse_file_read(s,f.fileno(),mode,False)==0 and l.sparse_file_write(s,out.fileno(),False,True,True)==0
    finally:l.sparse_file_destroy(s)
  outputs.append(p)
 assert sha(outputs[0])==sha(outputs[1]);p=outputs[0]
 with p.open('rb') as f:
  s=l.sparse_file_import(f.fileno(),True,True);strict=bool(s)
  if s:l.sparse_file_destroy(s)
 with tempfile.TemporaryDirectory(dir=d) as temp:
  out=pathlib.Path(temp)/'expanded.raw';subprocess.run([str(tool/'simg2img'),str(p),str(out)],env=env,check=True);assert out.stat().st_size==src.stat().st_size and sha(out)==sha(src)
  allocated=out.stat().st_blocks*512
 rows.append(dict(strict_crc_import=strict,name=name,source=str(src),logical=src.stat().st_size,source_allocated=src.stat().st_blocks*512,raw_sha=sha(src),block=block,mode=mode,crc=crc,wire=p.stat().st_size,wire_sha=sha(p),expanded_allocated=allocated))
print(json.dumps(rows,indent=2))
