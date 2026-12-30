"""Official F2FS tools create an ordinary owned multi-level file image."""
import pathlib,sys,os,subprocess,hashlib,json,gzip,shutil
tools=pathlib.Path(sys.argv[1]).absolute()/'root/usr/sbin';base=pathlib.Path(sys.argv[2]).absolute();base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LC_ALL='C.UTF-8')
def run(name,*args):return subprocess.run([str(tools/name),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
src=base/'src';src.mkdir(exist_ok=True)
length=17*1024*1024+137
data=(owner*3)[:length];assert len(data)==length
(src/'indirect.dat').write_bytes(data)
for p in [src/'indirect.dat',src]:os.utime(p,(1700000000,1700000000))
image=base/'indirect.f2fs'
with image.open('wb') as f:f.truncate(128<<20)
fmt=run('mkfs.f2fs','-f','-t','0','-U','d2fd9edd-af05-4890-b001-4e0b11110002','-T','1700000000','-l','ZS3F2FSIndirect','-O','extra_attr,inode_checksum',image)
load=run('sload.f2fs','-f',src,'-T','1700000000',image)
tree=run('fsck.f2fs','--dry-run','-t',image)
b=image.read_bytes();z=gzip.compress(b,compresslevel=6,mtime=0);(base/'indirect.f2fs.gz').write_bytes(z)
print(json.dumps(dict(file=image.name,fileBytes=len(b),fileSHA=sha(b),gzipSHA=sha(z),gzipBytes=len(z),payloadBytes=len(data),payloadSHA=sha(data),tree=tree.decode(errors='replace'),format=fmt.decode(errors='replace'),load=load.decode(errors='replace')),separators=(',',':')))
