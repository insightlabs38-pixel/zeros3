import pathlib,json,urllib.request,urllib.parse,hashlib,concurrent.futures
d=pathlib.Path(__file__).resolve().parent
a=json.loads((d/'pub-cdn-list.json').read_text())
base='https://cachelib-workload-sharing.s3.amazonaws.com/'
limit=16<<20
def read(x,start):
 key=x['key']; end=min(x['size']-1,start+limit-1);u=base+urllib.parse.quote(key,safe='/')
 req=urllib.request.Request(u,headers={'Range':f'bytes={start}-{end}','If-Match':x['etag'],'User-Agent':'ZeroS3 trace research'})
 with urllib.request.urlopen(req,timeout=45) as r:
  assert r.status==206,(key,r.status)
  assert r.headers.get('Content-Range')==f'bytes {start}-{end}/{x["size"]}',r.headers
  b=r.read(limit+1);assert len(b)==end-start+1
  etag=r.headers.get('ETag');assert etag==x['etag']
 out=d/(pathlib.Path(key).stem+f'-{start}.csv');out.write_bytes(b)
 return dict(key=key,url=u,start=start,end=end,total=x['size'],etag=etag,sha256=hashlib.sha256(b).hexdigest(),file=out.name,bytes=len(b))
files=[x for x in a if x['key'].endswith('.csv')]
assert len(files)==4
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as ex:
 jobs=[ex.submit(read,x,0) for x in files]+[ex.submit(read,x,x['size']//2) for x in files if '202504' in x['key']]
 results=[j.result() for j in jobs]
(d/'cdn-sample-receipts.json').write_text(json.dumps(results,indent=2));print(json.dumps(results,indent=2))
