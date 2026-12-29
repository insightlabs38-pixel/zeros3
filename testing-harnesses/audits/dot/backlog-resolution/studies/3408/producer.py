import pathlib,sys,os,subprocess,hashlib,tempfile,json,re
base=pathlib.Path(sys.argv[1]);tools=base/'zs-extfs3383/root';d=base/'zs-ext-update3408';d.mkdir(exist_ok=True)
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000100')
def call(t,*a):
 r=subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True,check=True);return r.stdout.decode()
def sha(p):
 h=hashlib.sha256()
 with p.open('rb')as f:
  for b in iter(lambda:f.read(1<<20),b''):h.update(b)
 return h.hexdigest()
src=base/'zs-ext-xattr3403/xattrs.img';source_sha=sha(src)
def generate(folder):
 p=folder/'updated.img';subprocess.run(['cp','--sparse=always',str(src),str(p)],check=True)
 sparse=folder/'sparse.bin'
 with sparse.open('wb')as f:f.truncate(7<<20);f.seek(123);f.write(b'known prefix UPDATED');f.seek(4<<20);f.write(b'new middle');f.seek(6<<20);f.write(b'known suffix')
 small=folder/'new.dat';small.write_bytes(bytes(range(256))*16)
 for z in (sparse,small):os.utime(z,(1610000100,1610000100))
 cmds=['link /alpha/hardlink /beta/renamed','unlink /alpha/hardlink','rm /alpha/source.raw','rm /alpha/sparse.bin',f'write {sparse} /alpha/sparse.bin','mkdir /newdir',f'write {small} /newdir/new.dat','ea_set /alpha/sparse.bin user.small changed','ea_set /beta/go user.linked changed-link-attribute']
 for c in cmds:call('debugfs','-w','-R',c,p)
 # Normalize only changed source inode clocks; original data/metadata unchanged unless edited.
 cmd=folder/'normalize.txt';lines=[]
 for path in ['/','/alpha','/beta','/alpha/sparse.bin','/newdir','/newdir/new.dat','/beta/go']:
  for k in ('atime','mtime','ctime','crtime'):lines.append(f'set_inode_field {path} {k} @1610000100')
  for k in ('atime_extra','mtime_extra','ctime_extra','crtime_extra'):lines.append(f'set_inode_field {path} {k} 0')
  for k in ('uid','gid'):lines.append(f'set_inode_field {path} {k} {0 if path=="/" else 1000}')
 cmd.write_text('\n'.join(lines)+'\n');call('debugfs','-w','-f',cmd,p);call('debugfs','-w','-R','set_super_value wtime @1610000100',p);repair=subprocess.run([str(tools/'usr/sbin/e2fsck'),'-f','-y',str(p)],env=env,capture_output=True);assert repair.returncode in (0,1);call('debugfs','-w','-R','set_super_value lastcheck @1610000100',p);call('debugfs','-w','-R','set_super_value wtime @1610000100',p);call('e2fsck','-f','-n',p)
 rows=[]
 for path in ['/alpha/sparse.bin','/beta/go','/beta/renamed','/newdir/new.dat']:
  dest=folder/('dump-'+path.rsplit('/',1)[1]);call('debugfs','-R',f'dump {path} {dest}',p)
  st=call('debugfs','-R',f'stat {path}',p);rows.append(dict(path=path,sha=sha(dest),inode=int(re.search(r'Inode: (\d+)',st).group(1)),size=dest.stat().st_size))
 assert rows[0]['sha']==sha(sparse) and rows[1]['sha']==rows[2]['sha'] and rows[1]['inode']==rows[2]['inode'] and rows[3]['sha']==sha(small)
 assert sha(src)==source_sha
 return dict(wire_sha=sha(p),rows=rows,repair_code=repair.returncode)
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,source_sha=source_sha,replay='two real independently edited generation images byte-identical, e2fsck clean'),indent=2))
