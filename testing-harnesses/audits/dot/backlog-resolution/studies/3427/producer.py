import pathlib,sys,os,subprocess,tempfile,json,hashlib,struct,zlib
base=pathlib.Path(sys.argv[1]);tool=base/'zs-gpt3426/root';d=base/'zs-gpt3427';d.mkdir(exist_ok=True)
env=dict(os.environ,LD_LIBRARY_PATH=f'{tool}/usr/lib/x86_64-linux-gnu:{tool}/lib/x86_64-linux-gnu')
def run(*args,input=None):return subprocess.run([str(tool/'usr/sbin/sfdisk'),*map(str,args)],env=env,input=input,capture_output=True,check=True).stdout
def digest(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
sources=[(base/'zs-extfs3384/ext4.img',1<<20,64<<20,'ext4-volume','11111111-2222-4333-8444-555555555555'),(base/'zs-vhd3360/ext2.raw',66<<20,4<<20,'ext2-volume','66666666-7777-4888-8999-aaaaaaaaaaaa')]
def generate(folder):
 receipts=[]
 for sector in (512,4096):
  p=folder/f'gpt-{sector}.img';p.touch();os.truncate(p,80<<20)
  script='label: gpt\nlabel-id: 12345678-1234-4234-9234-123456789abc\nunit: sectors\n'+''.join(f'start={start//sector}, size={length//sector}, type=0FC63DAF-8483-4772-8E79-3D69D8477DE4, uuid={guid}, name="{name}"\n' for _,start,length,name,guid in sources)
  run('--sector-size',sector,'--no-reread','--no-tell-kernel',p,input=script.encode())
  with p.open('r+b')as f:
   for src,start,length,name,guid in sources:
    with src.open('rb')as g:
     for at in range(0,length,1<<20):
      b=g.read(min(1<<20,length-at));assert len(b)==min(1<<20,length-at)
      if any(b):f.seek(start+at);f.write(b)
  run('--sector-size',sector,'--verify',p)
  table=json.loads(run('--sector-size',sector,'--json',p))['partitiontable']
  assert table['sectorsize']==sector and len(table['partitions'])==2
  with p.open('rb')as f:
   def read(off,n):f.seek(off);b=f.read(n);assert len(b)==n;return b
   def header(at):
    h=read(at*sector,sector);assert h[:8]==b'EFI PART';n,crc=struct.unpack_from('<II',h,12);z=bytearray(h[:n]);z[16:20]=bytes(4);assert zlib.crc32(z)==crc
    ent,count,size,checksum=struct.unpack_from('<QIII',h,72);a=read(ent*sector,count*size);assert zlib.crc32(a)==checksum;return a
   assert header(1)==header(p.stat().st_size//sector-1)
   rows=[]
   for i,(src,start,length,name,guid) in enumerate(sources):
    q=table['partitions'][i];assert q['start']*sector==start and q['size']*sector==length and q['name']==name and q['uuid'].lower()==guid
    h=hashlib.sha256()
    for at in range(0,length,1<<20):h.update(read(start+at,min(length-at,1<<20)))
    assert h.hexdigest()==digest(src);rows.append(dict(index=i+1,offset=start,length=length,name=name,guid=guid,sha=h.hexdigest()))
  receipts.append(dict(file=p.name,wire_sha=digest(p),wire_bytes=p.stat().st_size,sector=sector,partitions=rows))
 return receipts
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(receipts=first,producer=run('--version').decode().strip(),replay='two actual sfdisk-authored 512/4096-sector layouts byte-identical'),indent=2))
