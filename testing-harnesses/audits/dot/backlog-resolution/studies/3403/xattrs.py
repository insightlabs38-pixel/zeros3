import pathlib,sys,os,subprocess,hashlib,tempfile,json,struct,shutil
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-xattr3403';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a):return subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True,check=True).stdout.decode()
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
src=base/'zs-extfs3384/ext4.img';values=[('/alpha/sparse.bin','user.small',b'projection'),('/alpha/sparse.bin','user.binary',bytes(range(256))*4),('/alpha/sparse.bin','user.empty',b''),('/alpha/hardlink','user.linked',b'one-inode'),('/alpha/symlink','user.link',b'not-followed')]
def generate(folder):
 p=folder/'xattrs.img';subprocess.run(['cp','--sparse=always',str(src),str(p)],check=True)
 for i,(path,name,val) in enumerate(values):
  value=folder/f'value-{i}';value.write_bytes(val);call('debugfs','-w','-R',f'ea_set -f {value} {path} {name}',p)
 call('debugfs','-w','-R','set_super_value wtime @1610000000',p);call('e2fsck','-f','-n',p)
 receipts=[]
 for i,(path,name,val)in enumerate(values):
  dest=folder/f'output-{i}';call('debugfs','-R',f'ea_get -f {dest} {path} {name}',p);assert dest.read_bytes()==val
  receipts.append(dict(path=path,name=name,length=len(val),sha=sha(dest)))
 # Verify hardlink path view exposes the same attribute.
 dest=folder/'linked';call('debugfs','-R',f'ea_get -f {dest} /beta/go user.linked',p);assert dest.read_bytes()==b'one-inode'
 return dict(wire_sha=sha(p),source_sha=sha(src),receipts=receipts)
first=generate(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=generate(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,replay='two actual e2fsprogs attribute-edit images exactly equal; e2fsck clean'),indent=2))
