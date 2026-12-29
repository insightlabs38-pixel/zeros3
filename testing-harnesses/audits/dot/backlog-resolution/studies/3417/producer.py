import pathlib,sys,os,subprocess,hashlib,tempfile,struct,re,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-inline3417';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a):return subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True,check=True).stdout.decode()
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def generate(folder):
 src=folder/'source';src.mkdir();(src/'tiny').mkdir();(src/'tiny'/'a').write_bytes(b'A');(src/'tiny'/'b').write_bytes(b'B');os.symlink('f61',src/'link');os.symlink('x'*100,src/'longlink');(src/'medium').mkdir()
 for c in 'abcdef':(src/'medium'/c).write_bytes(c.encode())
 for n in (0,10,59,60,61,95,120,156,160,161,300):(src/f'f{n}').write_bytes(bytes((i*17+n)%256 for i in range(n)))
 for p in [src,*src.rglob('*')]:os.utime(p,(1610000000,1610000000),follow_symlinks=False)
 p=folder/'inline.img';p.touch();os.truncate(p,64<<20);call('mke2fs','-q','-F','-t','ext4','-O','inline_data','-b','4096','-I','256','-U','1647f804-5c53-4072-9f09-22ce382caf30','-E','lazy_itable_init=0,lazy_journal_init=0,hash_seed=aba0f8c2-61ae-4ec3-868f-11d7daf74a31','-d',src,p)
 cmd=folder/'normalize.txt';lines=[]
 for path in ['/','/lost+found']+['/'+str(z.relative_to(src))for z in sorted(src.rglob('*'))]:
  for k in ('atime','mtime','ctime','crtime'):lines.append(f'set_inode_field {path} {k} @1610000000')
  for k in ('atime_extra','mtime_extra','ctime_extra','crtime_extra'):lines.append(f'set_inode_field {path} {k} 0')
  for k in ('uid','gid'):lines.append(f'set_inode_field {path} {k} {0 if path in ("/","/lost+found") else 1000}')
 cmd.write_text('\n'.join(lines)+'\n');call('debugfs','-w','-f',cmd,p);call('e2fsck','-f','-n',p)
 rows=[]
 for z in sorted(x for x in src.rglob('*')if x.is_file()and not x.is_symlink()):
  path='/'+str(z.relative_to(src));st=call('debugfs','-R',f'stat {path}',p);dest=folder/('dump-'+str(z.relative_to(src)).replace('/','_'));call('debugfs','-R',f'dump {path} {dest}',p);logical=int(re.search(r'Size: (\d+)',st).group(1));assert logical==z.stat().st_size and dest.stat().st_size>=logical and dest.read_bytes()[:logical]==z.read_bytes()
  rows.append(dict(path=path,size=z.stat().st_size,sha=sha(z),debugfs_dump_bytes=dest.stat().st_size,inode=int(re.search(r'Inode: (\d+)',st).group(1)),inline=bool(int(re.search(r'Flags: (0x[0-9a-f]+)',st).group(1),16)&0x10000000)))
 st=call('debugfs','-R','stat /tiny',p);tiny_inline=bool(int(re.search(r'Flags: (0x[0-9a-f]+)',st).group(1),16)&0x10000000)
 assert any(x['inline']for x in rows) and tiny_inline
 mid=call('debugfs','-R','stat /medium',p);mid_list=call('debugfs','-R','ls -p /medium',p);assert all('/'+x+'/' in mid_list for x in 'abcdef');long=call('debugfs','-R','stat /longlink',p)
 return dict(wire_sha=sha(p),wire_bytes=p.stat().st_size,rows=rows,tiny_inline=tiny_inline,tiny_inode=int(re.search(r'Inode: (\d+)',st).group(1)),medium_inline=bool(int(re.search(r'Flags: (0x[0-9a-f]+)',mid).group(1),16)&0x10000000),medium_size=int(re.search(r'Size: (\d+)',mid).group(1)),medium_inode=int(re.search(r'Inode: (\d+)',mid).group(1)),long_symlink_inode=int(re.search(r'Inode: (\d+)',long).group(1)))
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,replay='two fresh actual ext4 inline_data producers identical, external full file hashes and e2fsck clean'),indent=2))
