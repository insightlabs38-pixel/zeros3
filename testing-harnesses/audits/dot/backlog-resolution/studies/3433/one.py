import pathlib,sys,os,subprocess,hashlib,tempfile,json
base=pathlib.Path(sys.argv[1]);tools=base/'zs-fat3429/root';d=pathlib.Path(sys.argv[2]);d.mkdir(exist_ok=True)
env=dict(os.environ,PATH=f'{tools}/usr/bin:{tools}/usr/sbin:'+os.environ['PATH'],LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',LC_ALL='C.UTF-8',TZ='UTC')
def call(t,*a):
 r=subprocess.run([t,*map(str,a)],env=env,capture_output=True,check=True);return r.stdout.decode('utf-8','replace')
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
src=d/'source';src.mkdir(exist_ok=True);go=base/'zs-dot.xdz0Ui/toolchain/go/bin/go';raw=base/'zs-vhd3360/ext2.raw'
files={
 'SHORT.TXT':b'FAT file allocation and actual directory metadata fixture\n',
 'Long file name with spaces.txt':go.read_bytes()[:20000],
 'é漢字.bin':raw.read_bytes()[:65536],
 'star-★-name.dat':go.read_bytes()[20000:45000],
 'empty.dat':b'',
 'Nested Dir/deep file.bin':raw.read_bytes()[65536:102400],
}
for name,data in files.items():
 p=src/name;p.parent.mkdir(exist_ok=True);p.write_bytes(data);os.utime(p,(1610000000,1610000000))
for i in range(12):
 p=src/f'fill{i:02d}.bin';p.write_bytes(bytes([i+1])*(256<<10));os.utime(p,(1610000000,1610000000))
fragment=src/'fragmented.bin';fragment.write_bytes(bytes(range(256))*(2<<20>>8));os.utime(fragment,(1610000000,1610000000))
receipts=[]
for fat,size in ((12,4<<20),(16,32<<20),(32,64<<20)):
 p=d/f'fat{fat}.img';p.touch();os.truncate(p,size)
 a=['--invariant','-F',str(fat),'-i','12345678','-n',f'FAT{fat}TEST']
 if fat==32:a+=['-s','1']
 call('mkfs.fat',*a,p)
 call('mmd','-i',p,'::/Nested Dir')
 expected=dict(files)
 for name in files:call('mcopy','-m','-i',p,src/name,'::/'+name)
 if fat==12:
  for i in range(12):name=f'fill{i:02d}.bin';call('mcopy','-m','-i',p,src/name,'::/'+name)
  for i in range(0,12,2):call('mdel','-i',p,f'::/fill{i:02d}.bin')
  call('mcopy','-m','-i',p,fragment,'::/fragmented.bin')
  for i in range(1,12,2):expected[f'fill{i:02d}.bin']=(src/f'fill{i:02d}.bin').read_bytes()
  expected['fragmented.bin']=fragment.read_bytes()
 call('fsck.fat','-n',p);got=call('mdir','-b','-s','-i',p,'::/')
 listed={x.removeprefix('::/') for x in got.splitlines()if x.startswith('::/')and not x.endswith('/')}
 assert listed==set(expected),(listed,set(expected))
 rows=[]
 for name,data in sorted(expected.items()):
  with tempfile.TemporaryDirectory(dir=d)as t:
   out=pathlib.Path(t)/'out';call('mcopy','-i',p,'::/'+name,out);assert out.read_bytes()==data
  rows.append(dict(path=name,size=len(data),sha=hashlib.sha256(data).hexdigest()))
 receipts.append(dict(file=p.name,wire_sha=sha(p),size=size,format=fat,rows=rows))
print(json.dumps(dict(receipts=receipts,source_go_sha=sha(go),source_raw_sha=sha(raw),producer='dosfstools4.2 and mtools4.0.48, actual unmodified producer images'),indent=2,ensure_ascii=False))
