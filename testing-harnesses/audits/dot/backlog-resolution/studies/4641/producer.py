"""Offline ext4 to Btrfs conversion of controlled sparse source; originals distinct."""
import pathlib,sys,os,hashlib,json,subprocess,gzip,shutil
et=pathlib.Path(sys.argv[1]).absolute()/'root';bt=pathlib.Path(sys.argv[2]).absolute()/'root';root=pathlib.Path(sys.argv[3]).absolute();root.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,LD_LIBRARY_PATH=str(et/'usr/lib/x86_64-linux-gnu')+':'+str(bt/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8',SOURCE_DATE_EPOCH='1700000000',E2FSPROGS_FAKE_TIME='1700000000',DETERMINISTIC_SEED='4641',MKE2FS_CONFIG=str(et/'etc/mke2fs.conf'))
def run(exe,*args):return subprocess.run([str(exe),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';src=root/'src';src.mkdir(exist_ok=True);rows=[]
for name,parts,size in [('sparse',[(0,owner[:113]),((12<<20)+13,owner[100:437]),((31<<20)+21,owner[900:1800])],32<<20),('dense',[(0,owner[100:100+200000])],200000),('tiny',[(0,owner[100:200])],100)]:
 p=src/name
 with p.open('wb') as f:
  for off,b in parts:f.seek(off);f.write(b)
  f.truncate(size)
 rows.append(dict(path='/'+name,size=size,sha=sha(p.read_bytes()),sourceAllocated=p.stat().st_blocks*512))
for p in list(src.rglob('*'))+[src]:os.utime(p,(1700000000,1700000000),follow_symlinks=False)
ext=root/'source.ext4';btrfs=root/'converted.btrfs'
with ext.open('wb') as f:f.truncate(256<<20)
mk=run(et/'usr/sbin/mke2fs','-q','-t','ext4','-F','-b','4096','-L','zs-4641','-U','7010abfd-af05-4890-b001-4e0b11114641','-E','lazy_itable_init=0,lazy_journal_init=0','-d',src,ext)
ck=run(et/'usr/sbin/e2fsck','-fn',ext);subprocess.run(['cp','--sparse=always',str(ext),str(btrfs)],check=True)
conv=run(bt/'usr/bin/btrfs-convert','--no-progress','--uuid','7010abfd-af05-4890-b001-4e0b11114642',btrfs);check=run(bt/'usr/bin/btrfs','check','--readonly',btrfs)
def hashfile(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  for z in iter(lambda:f.read(1<<20),b''):h.update(z)
 return h.hexdigest()
images=[]
for p in (ext,btrfs):
 archive=root/(p.name+'.gz')
 with p.open('rb') as fd,archive.open('wb') as o:
  with gzip.GzipFile(fileobj=o,mode='wb',compresslevel=4,filename='',mtime=0) as g:shutil.copyfileobj(fd,g,1<<20)
 images.append(dict(file=p.name,sha=hashfile(p),bytes=p.stat().st_size,allocated=p.stat().st_blocks*512,gzipSHA=hashfile(archive),gzipBytes=archive.stat().st_size))
print(json.dumps(dict(images=images,files=rows,mk=mk.decode(errors='replace'),extCheck=ck.decode(errors='replace'),convert=conv.decode(errors='replace'),btrfsCheck=check.decode(errors='replace')),separators=(',',':')))
