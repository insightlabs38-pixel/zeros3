"""Official makefs raw UFS1/UFS2 source-derived indirect file controls."""
import pathlib,sys,json,hashlib,os,subprocess,gzip,shutil
tool=pathlib.Path(sys.argv[1]).absolute()/'root/usr/sbin/makefs';base=pathlib.Path(sys.argv[2]).absolute();base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
src=base/'src';src.mkdir(exist_ok=True);(src/'nested').mkdir(exist_ok=True);files=[]
def put(name,data):
 p=src/name;p.write_bytes(data);files.append(dict(path='/'+name,bytes=len(data),sha=sha(data)))
put('tiny',owner[19:132]);put('large',owner[133:133+(6<<20)+37]);put('empty',b'')
with (src/'sparse').open('wb') as f:f.write(owner[19:132]);f.seek((5<<20)+13);f.write(owner[300:501]);f.truncate(6<<20)
p=src/'sparse';files.append(dict(path='/sparse',bytes=p.stat().st_size,sha=sha(p.read_bytes())))
if not (src/'alias').exists():os.link(src/'tiny',src/'alias')
files.append(dict(path='/alias',bytes=113,sha=sha((src/'alias').read_bytes())))
if not (src/'link').is_symlink():os.symlink('nested/entry-0000',src/'link')
long='nested/'+('/'.join(['component1234567890']*8))+'/target'
if not (src/'longlink').is_symlink():os.symlink(long,src/'longlink')
for i in range(300):put(f'nested/entry-{i:04d}',owner[19+i*31:19+i*31+17+i%47])
for p in list(src.rglob('*'))+[src]:os.utime(p,(1700000000,1700000000),follow_symlinks=False)
rows=[]
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
for version in (1,2):
 folder=base/f'ufs{version}';folder.mkdir(exist_ok=True);img=folder/'source.raw';cmd=[str(tool),'-t','ffs','-B','little','-T','1700000000','-o',f'version={version},bsize=4096,fsize=512','-s','32m',str(img),str(src)]
 p=subprocess.run(cmd,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True,env=dict(os.environ,LC_ALL='C.UTF-8'));archive=folder/'source.raw.gz'
 with img.open('rb') as fd,archive.open('wb') as out:
  with gzip.GzipFile(fileobj=out,mode='wb',compresslevel=5,mtime=0,filename='') as g:shutil.copyfileobj(fd,g,1<<20)
 rows.append(dict(file=folder.name+'/source.raw',version=version,sourceBytes=img.stat().st_size,sourceSHA=hashfile(img),allocated=img.stat().st_blocks*512,gzipBytes=archive.stat().st_size,gzipSHA=hashfile(archive),files=files,links=[dict(path='/link',targetSHA=sha(b'nested/entry-0000')),dict(path='/longlink',targetSHA=sha(long.encode()))],producer=p.stdout.decode(errors='replace')))
print(json.dumps(dict(rows=rows),separators=(',',':')))
