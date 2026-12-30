"""Official offline XFS prototype producer with actual short/block/leaf directories."""
import pathlib,sys,os,subprocess,hashlib,json,gzip,shutil
tool=pathlib.Path(sys.argv[1]).absolute()/'root';base=pathlib.Path(sys.argv[2]).absolute();base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LD_LIBRARY_PATH=str(tool/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):return subprocess.run([str(tool/'usr/sbin'/name),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';src=base/'src';src.mkdir(exist_ok=True);expected=[]
proto=['dummy','0 0','d--755 1000 1000']
def put(path,name,data,mode='644'):
 p=src/('p'+str(len(expected)));p.write_bytes(data);proto.append(f'{name} ---{mode} 1000 1000 {p}');expected.append(dict(path=path,bytes=len(data),sha=sha(data)))
put('/small','small',owner[13:44]);put('/large','large',owner[97:97+(1<<20)])
proto.append('link l--777 1000 1000 small')
for folder,count in [('block',30),('leaf',256)]:
 proto.append(f'{folder} d--755 1000 1000')
 for i in range(count):
  name=f'entry-{i:04d}-天气' if i%13==0 else f'entry-{i:04d}-record'
  at=200+i*37;put('/'+folder+'/'+name,name,owner[at:at+13+i%61])
 proto.append('$')
proto.append('$');pr=base/'prototype.txt';pr.write_text('\n'.join(proto)+'\n');img=base/'source.xfs'
with img.open('wb') as f:f.truncate(320<<20)
args=['-f','-K','-d','file,size=320m,agcount=4','-m','crc=1,bigtime=1,reflink=0,rmapbt=0','-i','size=512','-n','size=4096','-p',str(pr),str(img)]
log=run('mkfs.xfs',*args)
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
archive=base/'source.xfs.gz'
with img.open('rb') as f,archive.open('wb') as raw:
 with gzip.GzipFile(fileobj=raw,mode='wb',compresslevel=4,mtime=0,filename='') as g:shutil.copyfileobj(f,g,1<<20)
print(json.dumps(dict(file=img.name,sourceBytes=img.stat().st_size,sourceSHA=hashfile(img),allocated=img.stat().st_blocks*512,gzipBytes=archive.stat().st_size,gzipSHA=hashfile(archive),files=expected,linkSHA=sha(b'small'),producer=log.decode(errors='replace')),separators=(',',':')))
