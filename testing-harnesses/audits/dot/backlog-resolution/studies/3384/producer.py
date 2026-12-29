import pathlib,sys,os,subprocess,hashlib,tempfile,shutil,re,json
base=pathlib.Path(sys.argv[1]);tools=base/'zs-extfs3383/root';d=base/'zs-extfs3384';d.mkdir(exist_ok=True)
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(tool,*args):return subprocess.run([str(tools/'usr/sbin'/tool),*map(str,args)],env=env,capture_output=True,check=True)
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
raw=base/'zs-vhd3360/ext2.raw';exe=base/'zs-dot.xdz0Ui/toolchain/go/bin/go'
assert sha(raw)=='a6c2f0e39afe6c6ab432ca5465349fcefe8dc944398e97b2d957d3f89dbb5d80'
paths=['/','/lost+found','/alpha','/beta','/alpha/hardlink','/alpha/source.raw','/alpha/sparse.bin','/alpha/symlink','/beta/go','/empty']
regular=['/alpha/hardlink','/alpha/source.raw','/alpha/sparse.bin','/beta/go','/empty']
def generate(folder):
 src=folder/'source';src.mkdir(exist_ok=True);(src/'alpha').mkdir(exist_ok=True);(src/'beta').mkdir(exist_ok=True)
 shutil.copyfile(raw,src/'alpha/source.raw');shutil.copyfile(exe,src/'beta/go');os.chmod(src/'beta/go',0o755);os.chmod(src/'alpha/source.raw',0o644)
 os.link(src/'beta/go',src/'alpha/hardlink');os.symlink('../beta/go',src/'alpha/symlink')
 with (src/'alpha/sparse.bin').open('wb')as f:f.truncate(7<<20);f.seek(123);f.write(b'known prefix');f.seek(6<<20);f.write(b'known suffix')
 (src/'empty').touch()
 for p in [src,*src.rglob('*')]:os.utime(p,(1610000000,1610000000),follow_symlinks=False)
 commands=folder/'normalize.txt';lines=[]
 for p in paths:
  for name in ['atime','mtime','ctime','crtime']:lines.append(f'set_inode_field {p} {name} @1610000000')
  for name in ['atime_extra','mtime_extra','ctime_extra','crtime_extra']:lines.append(f'set_inode_field {p} {name} 0')
  for name in ['uid','gid']:lines.append(f'set_inode_field {p} {name} {0 if p in ("/","/lost+found") else 1000}')
 commands.write_text('\n'.join(lines)+'\n')
 receipts=[]
 for fmt in ('ext2','ext4'):
  image=folder/(fmt+'.img')
  with image.open('wb')as f:f.truncate(64<<20)
  call('mke2fs','-q','-F','-t',fmt,'-b','4096','-U','1647f804-5c53-4072-9f09-22ce382caf30','-E','lazy_itable_init=0,lazy_journal_init=0,hash_seed=aba0f8c2-61ae-4ec3-868f-11d7daf74a31','-d',src,image)
  c=call('debugfs','-w','-f',commands,image);assert b'not found' not in c.stderr and b'invalid' not in c.stderr.lower() and b'unknown' not in c.stderr.lower(),c.stderr
  ce=call('e2fsck','-f','-n',image)
  out=call('dumpe2fs','-h',image).stdout.decode()
  rows=[]
  for p in regular:
   with tempfile.TemporaryDirectory(dir=folder)as t:
    dest=pathlib.Path(t)/'body';call('debugfs','-R',f'dump {p} {dest}',image);expected=src/p.lstrip('/');assert sha(dest)==sha(expected)
    stat=call('debugfs','-R',f'stat {p}',image).stdout.decode()
    rows.append(dict(path=p,sha=sha(dest),size=dest.stat().st_size,inode=int(re.search(r'Inode: (\d+)',stat).group(1))))
  sym=call('debugfs','-R','stat /alpha/symlink',image).stdout.decode();assert 'Fast link dest: "../beta/go"' in sym
  assert rows[0]['inode']==rows[3]['inode']
  receipts.append(dict(file=image.name,wire_sha=sha(image),wire_bytes=image.stat().st_size,features=re.search(r'^Filesystem features:\s*(.*)$',out,re.M).group(1),rows=rows,symlink='../beta/go',e2fsck=ce.returncode))
 return receipts
# Each pass builds an independently created source tree and real ext filesystem.
if (d/'source').exists():shutil.rmtree(d/'source')
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(receipts=first,source_raw_sha=sha(raw),source_go_sha=sha(exe),producer='e2fsprogs 1.47.2',replay='two freshly generated source trees and filesystem images equal'),indent=2))
