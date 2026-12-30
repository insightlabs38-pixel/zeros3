"""Actual official big-endian UFS1/UFS2 makefs originals from pinned prior source."""
import pathlib,sys,subprocess,hashlib,json,gzip,shutil,os
tool=pathlib.Path(sys.argv[1]).absolute()/'root/usr/sbin/makefs';src=pathlib.Path(sys.argv[2]).absolute();root=pathlib.Path(sys.argv[3]).absolute();root.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();q=json.load(open('studies/4619/out/result.json'))['rows'];rows=[]
for x in q[0]['files']:assert sha((src/x['path'].lstrip('/')).read_bytes())==x['sha']
for x in q[0]['links']:assert sha(os.readlink(src/x['path'].lstrip('/')).encode())==x['targetSHA']
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
for v in (1,2):
 folder=root/f'ufs{v}';folder.mkdir(exist_ok=True);out=folder/'source.raw';p=subprocess.run([str(tool),'-t','ffs','-B','big','-T','1700000000','-o',f'version={v},bsize=4096,fsize=512','-s','32m',str(out),str(src)],stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True,env=dict(os.environ,LC_ALL='C.UTF-8'));archive=folder/'source.raw.gz'
 with out.open('rb') as fd,archive.open('wb') as dest:
  with gzip.GzipFile(fileobj=dest,mode='wb',compresslevel=5,mtime=0,filename='') as g:shutil.copyfileobj(fd,g,1<<20)
 rows.append(dict(file=folder.name+'/source.raw',version=v,sourceBytes=out.stat().st_size,sourceSHA=hashfile(out),allocated=out.stat().st_blocks*512,gzipBytes=archive.stat().st_size,gzipSHA=hashfile(archive),files=q[0]['files'],links=q[0]['links'],producer=p.stdout.decode(errors='replace')))
print(json.dumps(dict(rows=rows),separators=(',',':')))
