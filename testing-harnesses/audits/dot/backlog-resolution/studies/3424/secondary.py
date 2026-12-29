import pathlib,sys,os,subprocess,struct,re,json,hashlib,tempfile
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-inline-secondary3424';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a):return subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True,check=True).stdout.decode()
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
source=base/'zs-ext-inline3417/inline.img';source_sha=sha(source)
def generate(folder):
 p=folder/'secondary.img';subprocess.run(['cp','--sparse=always',str(source),str(p)],check=True)
 ino=int(re.search(r'Inode: (\d+)',call('debugfs','-R','stat /f0',p)).group(1));value=folder/'value.bin';value.write_bytes(struct.pack('<IHBB',ino,16,1,1)+b'c'+bytes(7))
 call('debugfs','-w','-R',f'ea_set -f {value} /tiny system.data',p);call('debugfs','-w','-R','set_inode_field /tiny size 76',p);call('debugfs','-w','-R','set_inode_field /f0 links_count 2',p);call('debugfs','-w','-R','set_super_value wtime @1610000000',p);call('e2fsck','-f','-n',p)
 out=call('debugfs','-R','ls -p /tiny',p);rows={x.split('/')[5]:int(x.split('/')[1])for x in out.splitlines()if x.startswith('/') and x.split('/')[5]not in ('','.','..')}
 assert set(rows)=={'a','b','c'} and rows['c']==ino and sha(source)==source_sha
 return dict(wire_sha=sha(p),source_sha=source_sha,rows=rows,inline_primary=60,inline_dirent_primary=56,inline_secondary=16,linked_inode=ino)
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,replay='two controlled e2fsprogs edits byte-identical, independent debugfs and clean e2fsck'),indent=2))
