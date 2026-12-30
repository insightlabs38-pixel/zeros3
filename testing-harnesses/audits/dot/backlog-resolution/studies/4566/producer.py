"""Official offline F2FS producer on owned source-derived fixtures."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
tools=pathlib.Path(sys.argv[1]).absolute()/'root/usr/sbin';base=pathlib.Path(sys.argv[2]).absolute();base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest();env=dict(os.environ,LC_ALL='C.UTF-8')
def run(name,*args):return subprocess.run([str(tools/name),*map(str,args)],env=env,stdout=subprocess.PIPE,stderr=subprocess.STDOUT,check=True).stdout
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
src=base/'src';src.mkdir(exist_ok=True);(src/'nested').mkdir(exist_ok=True)
files=[('tiny',owner[73:73+113]),('nested/text-天气',owner[691:691+733]),('large',owner[1537:1537+2*1024*1024]),('empty',b'')]
for name,data in files:(src/name).write_bytes(data)
s=src/'sparse'
with s.open('wb') as f:f.write(owner[277:277+173]);f.seek((2<<20)+13);f.write(owner[333:333+127]);f.truncate(4<<20)
if not (src/'alias').exists():os.link(src/'tiny',src/'alias')
if not (src/'link').is_symlink():os.symlink('nested/text-天气',src/'link')
for p in list(src.rglob('*'))+[src]:os.utime(p,(1700000000,1700000000),follow_symlinks=False)
rows=[]
for feature in ('base','extra_attr'):
 folder=base/feature;folder.mkdir(exist_ok=True);image=folder/'source.f2fs'
 with image.open('wb') as f:f.truncate(128<<20)
 args=['-f','-t','0','-U','d2fd9edd-af05-4890-b001-4e0b11110001','-T','1700000000','-l','ZeroS3F2FS']+(['-O','extra_attr,inode_checksum'] if feature=='extra_attr' else [])+[str(image)]
 fmt=run('mkfs.f2fs',*args);load=run('sload.f2fs','-f',src,'-T','1700000000',image);tree=run('fsck.f2fs','--dry-run','-t',image)
 b=image.read_bytes();z=gzip.compress(b,compresslevel=4,mtime=0);(folder/'source.f2fs.gz').write_bytes(z)
 entries=[dict(path=name,bytes=len(raw),sha=sha(raw)) for name,raw in files];entries.extend([dict(path='sparse',bytes=s.stat().st_size,sha=sha(s.read_bytes())),dict(path='alias',bytes=113,sha=sha(files[0][1]))])
 rows.append(dict(feature=feature,file=folder.name+'/source.f2fs',fileSHA=sha(b),fileBytes=len(b),gzipSHA=sha(z),gzipBytes=len(z),entries=entries,tree=tree.decode(errors='replace'),format=fmt.decode(errors='replace'),load=load.decode(errors='replace')))
print(json.dumps(dict(rows=rows,files=len(rows)),separators=(',',':')))
