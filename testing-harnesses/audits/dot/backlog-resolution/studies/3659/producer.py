import ctypes as C,hashlib,pathlib,struct,sys,os,subprocess,tempfile,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-android-sparse3535';libdir=d/'root/usr/lib/x86_64-linux-gnu/android';tool=d/'root/usr/bin';out=base/'zs-mixed-fill3659';out.mkdir(exist_ok=True);env=dict(os.environ,LD_LIBRARY_PATH=str(libdir));source=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert hashlib.sha256(source).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
for lib in ('liblog.so.0','libbase.so.0'):C.CDLL(str(libdir/lib),mode=C.RTLD_GLOBAL)
l=C.CDLL(str(libdir/'libsparse.so.0'));l.sparse_file_new.argtypes=[C.c_uint,C.c_int64];l.sparse_file_new.restype=C.c_void_p;l.sparse_file_add_fill.argtypes=[C.c_void_p,C.c_uint32,C.c_uint64,C.c_uint];l.sparse_file_add_fill.restype=C.c_int;l.sparse_file_add_data.argtypes=[C.c_void_p,C.c_void_p,C.c_uint64,C.c_uint];l.sparse_file_add_data.restype=C.c_int;l.sparse_file_write.argtypes=[C.c_void_p,C.c_int,C.c_bool,C.c_bool,C.c_bool];l.sparse_file_write.restype=C.c_int;l.sparse_file_destroy.argtypes=[C.c_void_p];l.sparse_file_destroy.restype=None
block=4096;records=[]
for name,blocks,first,second in [('mixed128MiB',32768,16384,8192),('mixed4TiB',1<<30,1<<28,1<<28)]:
 secondStart=20001 if blocks==32768 else (1<<29)+7
 spans=[(0,1,'raw',0),(3,first,'fill',0x78563412),(3+first,1,'raw',4096),(secondStart,second,'fill',0xabcdef02),(blocks-1,1,'raw',8192)]
 def make(path):
  s=l.sparse_file_new(block,blocks*block);assert s; keep=[]
  try:
   for pos,n,kind,val in spans:
    if kind=='raw':buf=C.create_string_buffer(source[val:val+block*n]);keep.append(buf);assert l.sparse_file_add_data(s,C.cast(buf,C.c_void_p),block*n,pos)==0
    else:
     at=0
     while at<n:
      k=min(n-at,(1<<30)//block);assert l.sparse_file_add_fill(s,val,k*block,pos+at)==0;at+=k
   with path.open('wb')as f:assert l.sparse_file_write(s,f.fileno(),False,True,False)==0
  finally:l.sparse_file_destroy(s)
 p=out/(name+'.simg');q=out/(name+'-replay.simg');make(p);make(q);wire=p.read_bytes();assert wire==q.read_bytes();head=struct.unpack_from('<I4H4I',wire);assert head[0]==0xed26ff3a and head[5]==block and head[6]==blocks;at=head[3];pos=0;got=[];rawhash=[]
 for _ in range(head[7]):
  ck=struct.unpack_from('<2H2I',wire,at);body=wire[at+12:at+ck[3]];kind=ck[0];n=ck[2];assert n>0 and pos+n<=blocks
  if kind==0xcac2:
   assert len(body)==4;val=struct.unpack('<I',body)[0];row=(pos,n,'fill',val)
   if got and got[-1][2:] == row[2:] and got[-1][0]+got[-1][1]==pos:prev=got.pop();row=(prev[0],prev[1]+n,'fill',val)
   got.append(row)
  elif kind==0xcac1:
   assert len(body)==n*block;match=next((x for x in spans if x[0]==pos and x[1]==n and x[2]=='raw'),None);assert match and body==source[match[3]:match[3]+n*block];got.append(match);rawhash.append(hashlib.sha256(body).hexdigest())
  else:assert kind==0xcac3 and len(body)==0
  at+=ck[3];pos+=n
 assert pos==blocks and at==len(wire) and got==spans
 expectedSHA=None
 if blocks==32768:
  h=hashlib.sha256();pos=0
  def feed(pattern,n):
   buf=pattern*((1<<20)//len(pattern));left=n
   while left:k=min(left,len(buf));h.update(buf[:k]);left-=k
  for at,n,kind,val in spans:
   feed(b'\0',(at-pos)*block)
   if kind=='raw':h.update(source[val:val+n*block])
   else:feed(struct.pack('<I',val),n*block)
   pos=at+n
  feed(b'\0',(blocks-pos)*block);expectedSHA=h.hexdigest()
  with tempfile.TemporaryDirectory(dir=out) as td:
   disk=pathlib.Path(td)/'raw';subprocess.run([str(tool/'simg2img'),str(p),str(disk)],env=env,check=True);assert disk.stat().st_size==blocks*block and hashlib.file_digest(disk.open('rb'),'sha256').hexdigest()==expectedSHA
 records.append(dict(name=name,path=str(p),logical=blocks*block,block=block,wire=len(wire),wire_sha=hashlib.sha256(wire).hexdigest(),actual_chunks=head[7],spans=spans,raw_block_sha=rawhash,expected_full_sha=expectedSHA,external_full=expectedSHA is not None,source_sha=hashlib.sha256(source).hexdigest()))
print(json.dumps(records,indent=2))
