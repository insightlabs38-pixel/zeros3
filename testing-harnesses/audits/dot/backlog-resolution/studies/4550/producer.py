"""Actual NTFS named data streams and extension-record attribute list."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
tools=pathlib.Path(sys.argv[1]).absolute()/'root';base=pathlib.Path(sys.argv[2]);base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):
 p=tools/('usr/sbin' if name in ('mkntfs','ntfscp') else 'usr/bin')/name;return subprocess.check_output([str(p),*map(str,args)],env=env,stderr=subprocess.PIPE)
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
rows=[]
for sector,count in ((512,56),(4096,60)):
 folder=base/f's{sector}';folder.mkdir(exist_ok=True);img=folder/'source.ntfs'
 with img.open('wb') as f:f.truncate(64<<20)
 run('mkntfs','-F','-T','-Q','-L','ZeroS3Streams','-c',4096,'-s',sector,img)
 files=[];p=folder/'input'
 for i in range(count+1):
  name='container.bin';stream=None if i==0 else f'attr-{i:03d}-'+('天气' if i%7==0 else 'data');n=317 if i==0 else (i*37)%2000;start=i*977;body=owner[start:start+n];p.write_bytes(body);os.utime(p,(1700000000,1700000000));args=['-t'] if stream is None else ['-N',stream];run('ntfscp',*args,img,p,'/'+name);files.append(dict(name=name,stream=stream,bytes=n,sha=sha(body)))
 p.unlink();listing=run('ntfsls','-i','-a',img).decode();assert len(listing.splitlines())==1
 for a in files:
  args=['-n',a['stream']] if a['stream'] else [];v=run('ntfscat',*args,img,'/'+a['name']);assert len(v)==a['bytes'] and sha(v)==a['sha']
 b=img.read_bytes();payload=gzip.compress(b,compresslevel=6,mtime=0);(folder/'source.ntfs.gz').write_bytes(payload);rows.append(dict(sector=sector,file=folder.name+'/source.ntfs',fileSHA=sha(b),fileBytes=len(b),gzipSHA=sha(payload),gzipBytes=len(payload),listing=listing,files=files))
print(json.dumps(dict(rows=rows,files=len(rows),streams=sum(len(r['files']) for r in rows)),separators=(',',':')))
