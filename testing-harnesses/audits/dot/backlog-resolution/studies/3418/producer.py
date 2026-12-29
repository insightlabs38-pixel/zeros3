import pathlib,sys,os,subprocess,hashlib,tempfile,re,json
base=pathlib.Path(sys.argv[1]);d=base/'zs-ext-unwritten3418';d.mkdir(exist_ok=True);tools=base/'zs-extfs3383/root'
env=dict(os.environ,LD_LIBRARY_PATH=f'{tools}/usr/lib/x86_64-linux-gnu:{tools}/lib/x86_64-linux-gnu',E2FSPROGS_FAKE_TIME='1610000000')
def call(t,*a):return subprocess.run([str(tools/'usr/sbin'/t),*map(str,a)],env=env,capture_output=True,check=True).stdout.decode()
def sha(p):return hashlib.sha256(p.read_bytes()).hexdigest()
def make(folder):
 p=folder/'unwritten.img';subprocess.run(['cp','--sparse=always',str(base/'zs-extfs3384/ext4.img'),str(p)],check=True)
 call('debugfs','-w','-R','fallocate /empty 0 15',p);call('debugfs','-w','-R','set_inode_field /empty size 65536',p);call('debugfs','-w','-R','set_super_value wtime @1610000000',p);call('e2fsck','-f','-n',p)
 ext=call('debugfs','-R','extents /empty',p);m=re.search(r'0\s*-\s*15\s+(\d+)\s*-\s*(\d+)\s+16\s+Uninit',ext);assert m;start,end=map(int,m.groups());assert end-start==15
 before=sha(p);control=folder/'unwritten-nonzero.img';subprocess.run(['cp','--sparse=always',str(p),str(control)],check=True)
 with control.open('r+b')as f:
  for b in (start,end):f.seek(b*4096);f.write(bytes([0x95])*4096)
 call('e2fsck','-f','-n',control)
 for x in (p,control):
  out=folder/'dump';call('debugfs','-R',f'dump /empty {out}',x);assert out.read_bytes()==bytes(65536);out.unlink()
 return dict(wire_sha=before,controlled_sha=sha(control),logical_sha=hashlib.sha256(bytes(65536)).hexdigest(),unwritten_bytes=65536,physical_nonzero_control_bytes=8192,physical_start=start)
first=make(d)
with tempfile.TemporaryDirectory(dir=d)as t:second=make(pathlib.Path(t))
assert first==second,(first,second)
print(json.dumps(dict(first,replay='two actual unwritten producers plus controlled owned physical-nonzero edits exactly equal, e2fsck clean'),indent=2))
