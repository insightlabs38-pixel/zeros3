"""Actual NTFS filesystem producer and external readback; source image retained compressed."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
tools=pathlib.Path(sys.argv[1]).absolute()/'root';base=pathlib.Path(sys.argv[2]);base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):
 p=tools/('usr/sbin' if name in ('mkntfs','ntfscp') else 'usr/bin')/name;return subprocess.check_output([str(p),*map(str,args)],env=env,stderr=subprocess.PIPE)
owner=pathlib.Path('/tmp/zs-base235/zeros3.go').read_bytes();assert sha(owner)=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
rows=[]
for cluster in (4096,8192):
 folder=base/f's4096c{cluster}';folder.mkdir(exist_ok=True);img=folder/'source.ntfs'
 with img.open('wb') as f:f.truncate(64<<20)
 run('mkntfs','-F','-T','-Q','-L','ZeroS3Study','-c',cluster,'-s',4096,img)
 files=[('tiny.txt',None,owner[53:53+113]),('empty',None,b''),('天气.txt',None,owner[531:531+313]),('large.bin',None,owner[1737:1737+524288]),('stream.bin',None,owner[1177:1177+173]),('stream.bin','note',owner[911:911+701]),('stream.bin','long',owner[3817:3817+61440])]
 metadata=[]
 for i,(name,stream,raw) in enumerate(files):
  p=folder/f'input{i}';p.write_bytes(raw);os.utime(p,(1700000000,1700000000));args=(['-N',stream] if stream else ['-t'])+[str(img),str(p),'/'+name];run('ntfscp',*args);args=(['-n',stream] if stream else [])+[str(img),'/'+name];got=run('ntfscat',*args);assert got==raw,(name,stream,len(got));metadata.append(dict(name=name,stream=stream,bytes=len(raw),sha=sha(raw)));p.unlink()
 listing=run('ntfsls','-i','-a',img).decode();b=img.read_bytes();payload=gzip.compress(b,compresslevel=6,mtime=0);(folder/'source.ntfs.gz').write_bytes(payload)
 rows.append(dict(cluster=cluster,sector=4096,file=str(folder.name+'/source.ntfs'),fileSHA=sha(b),fileBytes=len(b),gzipSHA=sha(payload),gzipBytes=len(payload),listing=listing,files=metadata))
print(json.dumps(dict(rows=rows,files=len(rows)),separators=(',',':')))
