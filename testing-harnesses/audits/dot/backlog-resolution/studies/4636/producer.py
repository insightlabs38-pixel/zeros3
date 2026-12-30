"""Create actual offline nested rootdir subvolumes and preserve original source."""
import pathlib,sys,os,hashlib,json,subprocess,gzip,shutil
tool=pathlib.Path(sys.argv[1]).absolute()/'root';root=pathlib.Path(sys.argv[2]).absolute();root.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',SOURCE_DATE_EPOCH='1700000000',DETERMINISTIC_SEED='16363')
def run(exe,*args):return subprocess.run([str(tool/exe),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';src=root/'src';src.mkdir(exist_ok=True);rows=[]
for i,path in enumerate(['same','alpha/same','alpha/nested/same','beta/same','ordinary/same','alpha/large','beta/large']):
 p=src/path;p.parent.mkdir(exist_ok=True,parents=True);n=(1<<19)+17 if path.endswith('large') else 31+i;data=owner[123+i*1024:123+i*1024+n];p.write_bytes(data);rows.append(dict(path='/'+path,size=len(data),sha=sha(data)))
for p in list(src.rglob('*'))+[src]:os.utime(p,(1700000000,1700000000),follow_symlinks=False)
img=root/'source.btrfs'
with img.open('wb') as f:f.truncate(128<<20)
log=run('usr/sbin/mkfs.btrfs','-f','-K','-d','single','-m','dup','-n','16384','--checksum','crc32c','--compress','zstd:3','-U','7010abfd-af05-4890-b001-4e0b11116363','--rootdir',src,'--subvol','rw:alpha','--subvol','ro:alpha/nested','--subvol','default-ro:beta',img)
check=run('usr/bin/btrfs','check','--readonly',img)
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
archive=root/'source.btrfs.gz'
with img.open('rb') as f,archive.open('wb') as o:
 with gzip.GzipFile(fileobj=o,mode='wb',compresslevel=4,filename='',mtime=0) as g:shutil.copyfileobj(f,g,1<<20)
print(json.dumps(dict(file=img.name,sourceSHA=hashfile(img),sourceBytes=img.stat().st_size,allocated=img.stat().st_blocks*512,gzipBytes=archive.stat().st_size,gzipSHA=hashfile(archive),files=rows,producer=log.decode(errors='replace'),check=check.decode(errors='replace')),separators=(',',':')))
