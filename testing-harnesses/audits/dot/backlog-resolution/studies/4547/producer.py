"""External NTFS root-index multi-record directory producer, exact owned source."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
tools=pathlib.Path(sys.argv[1]).absolute()/'root';base=pathlib.Path(sys.argv[2]);base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):
 p=tools/('usr/sbin' if name in ('mkntfs','ntfscp') else 'usr/bin')/name;return subprocess.check_output([str(p),*map(str,args)],env=env,stderr=subprocess.PIPE)
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
rows=[]
for sector,count in ((512,257),(4096,129)):
 folder=base/f's{sector}';folder.mkdir(exist_ok=True);img=folder/'source.ntfs'
 with img.open('wb') as f:f.truncate(64<<20)
 run('mkntfs','-F','-T','-Q','-L','ZeroS3Index','-c',4096,'-s',sector,img)
 files=[];p=folder/'input'
 for i in range(count):
  name=f'{i:04d}-' + ('天气' if i%7==0 else 'sample')+'-'+('abcdefghij'*(1+i%8))+'.dat';n=37+(i*73)%211;body=owner[(i*997)%(len(owner)-n):(i*997)%(len(owner)-n)+n];p.write_bytes(body);os.utime(p,(1700000000,1700000000));run('ntfscp','-t',img,p,'/'+name);files.append(dict(name=name,bytes=n,sha=sha(body)))
 p.unlink();listing=run('ntfsls','-i','-a',img).decode();assert len(listing.splitlines())==count
 expected={a['name']:a for a in files}
 for line in listing.splitlines():
  inode,name=line.split(maxsplit=1);a=expected[name];v=run('ntfscat',img,'/'+name);assert len(v)==a['bytes'] and sha(v)==a['sha'];a['inode']=int(inode)
 b=img.read_bytes();payload=gzip.compress(b,compresslevel=6,mtime=0);(folder/'source.ntfs.gz').write_bytes(payload);rows.append(dict(sector=sector,file=folder.name+'/source.ntfs',fileSHA=sha(b),fileBytes=len(b),gzipSHA=sha(payload),gzipBytes=len(payload),listing=listing,files=files))
print(json.dumps(dict(rows=rows,files=len(rows),names=sum(len(r['files']) for r in rows)),separators=(',',':')))
