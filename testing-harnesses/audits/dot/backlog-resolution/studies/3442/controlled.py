import pathlib,struct,hashlib,sys,shutil,json,subprocess
base=pathlib.Path(sys.argv[1]);d=base/'zs-exfat3435';src=d/'actual3440a/actual.img';dst=d/'valid-tail3442.img';shutil.copyfile(src,dst)
u32=lambda b,i:struct.unpack_from('<I',b,i)[0]
u64=lambda b,i:struct.unpack_from('<Q',b,i)[0]
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
with dst.open('r+b')as f:
 b=f.read(512);sec=1<<b[108];cl=sec*(1<<b[109]);heap=u32(b,88)*sec;root=u32(b,96);off=heap+(root-2)*cl
 f.seek(off);data=f.read(cl);pos=0;found=False
 while pos<len(data):
  a=data[pos:pos+32]
  if a[0]==0:break
  if a[0]!=0x85:pos+=32;continue
  group=bytearray(data[pos:pos+(a[1]+1)*32]);stream=group[32:64];ln=stream[3];name=b''.join(group[k+2:k+32]for k in range(64,len(group),32)).decode('utf-16le')[:ln]
  if name!='Long café 漢字 ★.bin':pos+=len(group);continue
  assert u64(stream,8)==u64(stream,24)==20000 and stream[1]&2
  physical=heap+(u32(stream,20)-2)*cl;f.seek(physical);raw=f.read(20000);assert any(raw[9216:])
  struct.pack_into('<Q',group,40,9216);c=0
  for i,x in enumerate(group):
   if i not in (2,3):c=(((c>>1)|((c&1)<<15))+x)&0xffff
  struct.pack_into('<H',group,2,c);f.seek(off+pos);f.write(group);found=True;break
 assert found
subprocess.run([str(base/'zs-fat3429/root/usr/sbin/fsck.exfat'),'-n',str(dst)],check=True,stdout=sys.stderr)
print(json.dumps(dict(file=dst.name,source_sha=sha(src),wire_sha=sha(dst),logical=20000,valid=9216,nonzero_tail=sum(x!=0 for x in raw[9216:]),expected_sha=hashlib.sha256(raw[:9216]+bytes(20000-9216)).hexdigest(),physical_sha=hashlib.sha256(raw).hexdigest(),set_checksum=c),indent=2))
