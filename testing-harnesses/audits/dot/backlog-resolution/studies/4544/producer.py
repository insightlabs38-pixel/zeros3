"""Actual user-owned NTFS sparse extension and allocated-hole control via official utilities."""
import pathlib,sys,os,subprocess,hashlib,json,gzip
tools=pathlib.Path(sys.argv[1]).absolute()/'root';base=pathlib.Path(sys.argv[2]);base.mkdir(exist_ok=True);sha=lambda b:hashlib.sha256(b).hexdigest()
env=dict(os.environ,LD_LIBRARY_PATH=str(tools/'usr/lib/x86_64-linux-gnu'),LC_ALL='C.UTF-8')
def run(name,*args):return subprocess.check_output([str(tools/'usr/bin'/name),*map(str,args)],env=env,stderr=subprocess.PIPE)
q=json.load(open('studies/4540/out/result.json'))['rows'][0];original=gzip.decompress(pathlib.Path('studies/4540/fixtures/c4096.ntfs.gz').read_bytes());assert sha(original)==q['fileSHA']
rows=[]
for mode in ('sparse',):
 folder=base/mode;folder.mkdir(exist_ok=True);img=folder/'source.ntfs'
 with img.open('wb') as f:
  for i in range(0,len(original),65536):
   z=original[i:i+65536]
   if any(z):f.write(z)
   else:f.seek(len(z),1)
  f.truncate(len(original))
 prefix=run('ntfscat',img,'/tiny.txt');assert len(prefix)==113
 run('ntfstruncate',img,64,4194304)
 if mode=='allocated':run('ntfsfallocate','-n','-o',2097152,'-l',4096,img,'/tiny.txt')
 got=run('ntfscat',img,'/tiny.txt');assert got==prefix+b'\0'*(4194304-len(prefix));b=img.read_bytes();payload=gzip.compress(b,compresslevel=6,mtime=0);(folder/'source.ntfs.gz').write_bytes(payload);listing=run('ntfsls','-i','-a',img).decode()
 rows.append(dict(cluster=4096,file=mode+'/source.ntfs',fileSHA=sha(b),fileBytes=len(b),gzipSHA=sha(payload),gzipBytes=len(payload),listing=listing,files=[dict(name='tiny.txt',stream=None,bytes=len(got),sha=sha(got))],mode=mode))
print(json.dumps(dict(rows=rows,files=len(rows)),separators=(',',':')))
