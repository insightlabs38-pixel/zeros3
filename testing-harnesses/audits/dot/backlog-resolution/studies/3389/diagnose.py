import pathlib,sys,os,tempfile,subprocess,hashlib,struct,re,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-extfs3388';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a,ok=(0,)):
 r=subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True);assert r.returncode in ok,(r.returncode,r.stdout[-2000:],r.stderr[-2000:]);return r
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
def gen(folder):
 src=folder/'source';src.mkdir();big=src/'bigdir';big.mkdir()
 names=[f'entry-{i:06d}.dat' for i in range(1536)]
 for name in names:(big/name).touch()
 with (src/'fragmented.bin').open('wb')as f:
  f.truncate(2<<20)
  for k in range(0,512,2):f.seek(k*4096);f.write(hashlib.sha256(struct.pack('<I',k)).digest()*128)
 for p in [src,*src.rglob('*')]:os.utime(p,(1610000000,1610000000),follow_symlinks=False)
 image=folder/'extent-htree.img';image.touch();os.truncate(image,64<<20)
 call('mke2fs','-q','-F','-t','ext4','-b','4096','-U','1647f804-5c53-4072-9f09-22ce382caf30','-E','lazy_itable_init=0,lazy_journal_init=0,hash_seed=aba0f8c2-61ae-4ec3-868f-11d7daf74a31','-d',src,image)
 # Normalize clock/owner once, then let e2fsck rebuild HTree and checksums.
 commands=folder/'normalize.txt';lines=[]
 for p in ['/','/lost+found','/bigdir','/fragmented.bin']+['/bigdir/'+n for n in names]:
  for k in ('atime','mtime','ctime','crtime'):lines.append(f'set_inode_field {p} {k} @1610000000')
  for k in ('atime_extra','mtime_extra','ctime_extra','crtime_extra'):lines.append(f'set_inode_field {p} {k} 0')
  for k in ('uid','gid'):lines.append(f'set_inode_field {p} {k} {0 if p in ("/","/lost+found") else 1000}')
 commands.write_text('\n'.join(lines)+'\n');call('debugfs','-w','-f',commands,image)
 call('e2fsck','-f','-D','-y',image,ok=(0,1));call('e2fsck','-f','-n',image)
 out=call('debugfs','-R','ls -p /bigdir',image).stdout.decode().splitlines()
 rows=[x.split('/')[5] for x in out if x.startswith('/') and x.split('/')[5] not in ('.','..')];assert sorted(rows)==sorted(names)
 ds=call('debugfs','-R','stat /bigdir',image).stdout.decode();assert 'Flags: 0x81000' in ds
 fs=call('debugfs','-R','stat /fragmented.bin',image).stdout.decode();ext=call('debugfs','-R','extents /fragmented.bin',image).stdout.decode()
 htree=call('debugfs','-R','htree_dump /bigdir',image).stdout.decode()
 with tempfile.TemporaryDirectory(dir=folder)as t:
  dest=pathlib.Path(t)/'data';call('debugfs','-R',f'dump /fragmented.bin {dest}',image);assert sha(dest)==sha(src/'fragmented.bin')
 return dict(wire_sha=sha(image),wire_bytes=image.stat().st_size,names=len(rows),name_sha=hashlib.sha256('\n'.join(sorted(rows)).encode()).hexdigest(),fragment_sha=sha(src/'fragmented.bin'),fragment_inode=int(re.search(r'Inode: (\d+)',fs).group(1)),directory_inode=int(re.search(r'Inode: (\d+)',ds).group(1)),directory_size=int(re.search(r'Size: (\d+)',ds).group(1)),extent_rows=ext.count('\n'),extent_header=ext.splitlines()[:10],htree_header=htree.splitlines()[:20])
a=base/'zs-extfs3389-a';b=base/'zs-extfs3389-b';a.mkdir(exist_ok=True);b.mkdir(exist_ok=True)
first=gen(a);second=gen(b)
x=(a/'extent-htree.img').read_bytes();y=(b/'extent-htree.img').read_bytes()
diff=[i for i,(u,v) in enumerate(zip(x,y)) if u!=v]
groups={}
for i in diff:groups[i//4096]=groups.get(i//4096,0)+1
print(json.dumps(dict(first=first,second=second,difference_bytes=len(diff),blocks=groups,first_differences=[(i,x[i],y[i])for i in diff[:128]]),indent=2))
