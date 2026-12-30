"""Official offline Btrfs rootdir original producer, zlib and zstd profiles."""
import pathlib,sys,os,hashlib,json,subprocess,gzip,shutil
tool=pathlib.Path(sys.argv[1]).absolute()/'root';root=pathlib.Path(sys.argv[2]).absolute();root.mkdir(exist_ok=True);sha=lambda z:hashlib.sha256(z).hexdigest();env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',SOURCE_DATE_EPOCH='1700000000',DETERMINISTIC_SEED='12917')
def run(exe,*args):return subprocess.run([str(tool/exe),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';src=root/'src';src.mkdir(exist_ok=True);(src/'nested').mkdir(exist_ok=True);files=[]
def put(name,data):
 p=src/name;p.write_bytes(data);files.append(dict(path='/'+name,size=len(data),sha=sha(data)))
put('tiny',owner[31:144]);put('empty',b'');put('large',owner[123:123+(2<<20)+7]);put('dense-zero',bytes(512<<10))
p=src/'sparse'
with p.open('wb') as f:f.write(owner[129:293]);f.seek((3<<20)+17);f.write(owner[313:733]);f.truncate(4<<20)
files.append(dict(path='/sparse',size=p.stat().st_size,sha=sha(p.read_bytes())))
if not (src/'alias').exists():os.link(src/'tiny',src/'alias')
files.append(dict(path='/alias',size=113,sha=sha((src/'alias').read_bytes())))
if not (src/'link').is_symlink():os.symlink('nested/file-000',src/'link')
for i in range(40):put(f'nested/file-{i:03d}',owner[401+i*23:401+i*23+31+i%13])
os.setxattr(src/'nested/file-000','user.control',owner[123:153])
for p in list(src.rglob('*'))+[src]:os.utime(p,(1700000000,1700000000),follow_symlinks=False)
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
rows=[]
for name,node,meta,csum,codec,uid in [('zlib-single',4096,'single','crc32c','zlib:6','7010abfd-af05-4890-b001-4e0b11110001'),('zstd-dup',16384,'dup','sha256','zstd:5','7010abfd-af05-4890-b001-4e0b11110002')]:
 folder=root/name;folder.mkdir(exist_ok=True);img=folder/'source.btrfs'
 with img.open('wb') as f:f.truncate(128<<20)
 log=run('usr/sbin/mkfs.btrfs','-f','-K','-d','single','-m',meta,'-n',str(node),'--checksum',csum,'--compress',codec,'-U',uid,'--rootdir',src,img)
 check=run('usr/bin/btrfs','check','--readonly',img)
 archive=folder/'source.btrfs.gz'
 with img.open('rb') as fd,archive.open('wb') as out:
  with gzip.GzipFile(fileobj=out,mode='wb',compresslevel=4,filename='',mtime=0) as g:shutil.copyfileobj(fd,g,1<<20)
 rows.append(dict(file=folder.name+'/source.btrfs',profile=name,nodeBytes=node,metadataProfile=meta,checksum=csum,codec=codec,sourceBytes=img.stat().st_size,sourceSHA=hashfile(img),allocated=img.stat().st_blocks*512,gzipBytes=archive.stat().st_size,gzipSHA=hashfile(archive),files=files,xattrSHA=sha(owner[123:153]),linkSHA=sha(b'nested/file-000'),producer=log.decode(errors='replace'),check=check.decode(errors='replace')))
print(json.dumps(dict(rows=rows),separators=(',',':')))
