import pathlib,sys,json,hashlib,urllib.request,concurrent.futures
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
versions=['4.2','4.2.5','4.2.10','4.2.15','4.2.20','5.0','5.0.3','5.0.6','5.0.10','5.1','5.1.3','5.1.6']
def acquire(v):
 url=f'https://pypi.org/pypi/Django/{v}/json'
 with urllib.request.urlopen(url,timeout=45)as f:d=json.load(f)
 files=[x for x in d['urls'] if x['filename'].endswith('-py3-none-any.whl')]
 assert len(files)==1,(v,[x['filename']for x in files])
 x=files[0];p=root/x['filename']
 b=urllib.request.urlopen(x['url'],timeout=90).read()
 got=hashlib.sha256(b).hexdigest();assert got==x['digests']['sha256']and len(b)==x['size']
 p.write_bytes(b)
 return dict(version=v,file=p.name,bytes=x['size'],sha256=got,url=x['url'],source=url,uploaded=x['upload_time_iso_8601'],release_first_upload=min(z['upload_time_iso_8601']for z in d['urls']))
with concurrent.futures.ThreadPoolExecutor(max_workers=3)as pool:r=list(pool.map(acquire,versions))
r.sort(key=lambda x:(x['release_first_upload'],x['version']))
print(json.dumps(r,separators=(',',':'),sort_keys=True))
