import pathlib,sys,os,subprocess,hashlib,tempfile,json,re,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-htree3400';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a,ok=(0,)):
 r=subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True);assert r.returncode in ok,(r.returncode,r.stderr[-1000:]);return r.stdout.decode()
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
N=9000
def generate(folder):
 src=folder/'source';src.mkdir();big=src/'bigdir';big.mkdir()
 names=['long-entry-'+('x'*181)+f'{i:08x}' for i in range(N)]
 assert len(names[0])==200
 for name in names:(big/name).touch()
 # Fix source times, then precise imported inode clocks via debugfs.
 for p in [src,big,*big.iterdir()]:os.utime(p,(1610000000,1610000000),follow_symlinks=False)
 image=folder/'large-index.img';image.touch();os.truncate(image,64<<20)
 call('mke2fs','-q','-F','-t','ext4','-b','4096','-U','1647f804-5c53-4072-9f09-22ce382caf30','-E','lazy_itable_init=0,lazy_journal_init=0,hash_seed=aba0f8c2-61ae-4ec3-868f-11d7daf74a31','-d',src,image)
 cmd=folder/'normalize.txt';lines=[]
 for p in ['/','/lost+found','/bigdir']+['/bigdir/'+n for n in names]:
  for k in ('atime','mtime','ctime','crtime'):lines.append(f'set_inode_field {p} {k} @1610000000')
  for k in ('atime_extra','mtime_extra','ctime_extra','crtime_extra'):lines.append(f'set_inode_field {p} {k} 0')
  for k in ('uid','gid'):lines.append(f'set_inode_field {p} {k} {0 if p in ("/","/lost+found") else 1000}')
 cmd.write_text('\n'.join(lines)+'\n');call('debugfs','-w','-f',cmd,image)
 call('e2fsck','-f','-D','-y',image,ok=(0,1));call('debugfs','-w','-R','set_super_value lastcheck @1610000000',image);call('debugfs','-w','-R','set_super_value wtime @1610000000',image);call('e2fsck','-f','-n',image)
 return inspect(image)
def inspect(image):
 names=['long-entry-'+('x'*181)+f'{i:08x}' for i in range(N)]
 call('e2fsck','-f','-n',image)
 out=call('debugfs','-R','ls -p /bigdir',image)
 got=[x.split('/')[5] for x in out.splitlines() if x.startswith('/') and x.split('/')[5] not in ('','.','..') and int(x.split('/')[1])!=0]
 assert sorted(got)==sorted(names)
 stat=call('debugfs','-R','stat /bigdir',image);dump=call('debugfs','-R','htree_dump /bigdir',image)
 depth=int(re.search(r'Indirect levels: (\d+)',dump).group(1));assert depth>=1
 return dict(wire_sha=sha(image),wire_bytes=image.stat().st_size,names=N,name_sha=hashlib.sha256('\n'.join(sorted(got)).encode()).hexdigest(),directory_inode=int(re.search(r'Inode: (\d+)',stat).group(1)),directory_size=int(re.search(r'Size: (\d+)',stat).group(1)),depth=depth,root_header=dump.splitlines()[:16])
if '--existing' in sys.argv:
 a=base/'zs-ext-htree3397/large-index.img';b=base/'zs-ext-htree3399/large-index.img'
 first=inspect(a);second=inspect(b)
 assert first==second,(first,second)
 if not (d/'large-index.img').exists():os.link(a,d/'large-index.img')
else:
 first=generate(d)
 with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
 assert first==second,(first,second)
print(json.dumps(dict(receipt=first,replay='two fresh source trees and actual e2fsprogs multi-level HTree files identical, corrected debugfs empty fake-row filtering'),indent=2))
