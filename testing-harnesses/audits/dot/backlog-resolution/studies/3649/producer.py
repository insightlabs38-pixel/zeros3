import pathlib,sys,os,hashlib,struct,subprocess,json,tempfile,ctypes as C,zlib
base=pathlib.Path(sys.argv[1]);tools=base/'zs-android-sparse3535/root/usr/bin';lib=base/'zs-android-sparse3535/root/usr/lib/x86_64-linux-gnu/android';env=dict(os.environ,LD_LIBRARY_PATH=str(lib));out=base/'zs-repeat-fill3649';out.mkdir(exist_ok=True);pattern=bytes.fromhex('12345678');block=4096;buf=pattern*(1<<18);records=[]
for name,blocks in [('radix',16384),('partial',16387)]:
 with tempfile.TemporaryDirectory(dir=out) as d:
  raw=pathlib.Path(d)/'source.raw';size=blocks*block
  with raw.open('wb')as f:
   left=size
   while left:n=min(left,len(buf));f.write(buf[:n]);left-=n
  want=hashlib.file_digest(raw.open('rb'),'sha256').hexdigest();p=out/(name+'.simg');q=out/(name+'-replay.simg');subprocess.run([str(tools/'img2simg'),str(raw),str(p),str(block)],env=env,check=True);subprocess.run([str(tools/'img2simg'),str(raw),str(q),str(block)],env=env,check=True);assert p.read_bytes()==q.read_bytes();wire=p.read_bytes();head=struct.unpack_from('<I4H4I',wire);assert head[0]==0xed26ff3a and head[6]==blocks
  at=head[3];count=0
  for _ in range(head[7]):
   chunk=struct.unpack_from('<2H2I',wire,at);assert chunk[0]==0xcac2 and chunk[3]==16 and wire[at+12:at+16]==pattern;count+=chunk[2];at+=chunk[3]
  assert count==blocks and at==len(wire)
  expanded=pathlib.Path(d)/'expanded.raw';subprocess.run([str(tools/'simg2img'),str(p),str(expanded)],env=env,check=True);assert expanded.stat().st_size==size and hashlib.file_digest(expanded.open('rb'),'sha256').hexdigest()==want;records.append(dict(name=name,path=str(p),logical=size,blocks=blocks,block=block,wire=len(wire),wire_sha=hashlib.sha256(wire).hexdigest(),raw_sha=want,pattern=pattern.hex(),external_full=True))
# Independent libz crc32_combine of repeated 4-byte pattern for giant virtual sample;
# no dense materialization and no external full decoder claim.
libz=C.CDLL('libz.so.1');libz.crc32_combine64.argtypes=[C.c_ulong,C.c_ulong,C.c_longlong];libz.crc32_combine64.restype=C.c_ulong
size=4<<40;n=size//4;crc=0;x=zlib.crc32(pattern);span=4
while n:
 if n&1:crc=libz.crc32_combine64(crc,x,span)
 n>>=1
 if n:x=libz.crc32_combine64(x,x,span);span*=2
p=out/'virtual4TiB.simg';p.write_bytes(struct.pack('<I4H4I',0xed26ff3a,1,0,28,12,block,size//block,1,crc)+struct.pack('<2H2I',0xcac2,0,size//block,16)+pattern);records.append(dict(name='virtual4TiB',path=str(p),logical=size,blocks=size//block,block=block,wire=p.stat().st_size,wire_sha=hashlib.sha256(p.read_bytes()).hexdigest(),crc=crc,pattern=pattern.hex(),external_full=False));print(json.dumps(records,indent=2))
