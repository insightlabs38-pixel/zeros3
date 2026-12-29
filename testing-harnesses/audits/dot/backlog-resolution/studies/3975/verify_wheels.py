import pathlib,sys,json,hashlib,urllib.request,concurrent.futures
root=pathlib.Path(sys.argv[1]);versions=['1.4.46','1.4.47','1.4.49','1.4.50','1.4.52','1.4.54','2.0.0','2.0.5','2.0.10','2.0.15','2.0.20','2.0.25','2.0.30','2.0.35','2.0.40']
def verify(v):
 matches=list(root.glob(f'*{v}-*.whl'));assert len(matches)==1
 p=matches[0];url=f'https://pypi.org/pypi/SQLAlchemy/{v}/json'
 with urllib.request.urlopen(url,timeout=30)as f:d=json.load(f)
 x=next(x for x in d['urls']if x['filename']==p.name)
 got=hashlib.sha256(p.read_bytes()).hexdigest()
 assert got==x['digests']['sha256'] and p.stat().st_size==x['size']
 return dict(version=v,file=p.name,bytes=x['size'],sha256=got,url=x['url'],source=url,uploaded=x['upload_time_iso_8601'],release_first_upload=min(z['upload_time_iso_8601'] for z in d['urls']))
with concurrent.futures.ThreadPoolExecutor(max_workers=3)as pool:result=list(pool.map(verify,versions))
result.sort(key=lambda x:(x['release_first_upload'],x['version']))
print(json.dumps(result,separators=(',',':'),sort_keys=True))
