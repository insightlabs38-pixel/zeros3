import pathlib,sys,hashlib,urllib.request,json,gzip
dest=pathlib.Path(sys.argv[1]);dest.mkdir(exist_ok=True);base='https://math.nist.gov/pub/MatrixMarket2/Harwell-Boeing/';out=[]
for name,sub in [('bcsstk14','bcsstruc2'),('bcsstk16','bcsstruc2'),('plat362','platz'),('plsk1919','platz'),('plskz362','platz')]:
 url=base+sub+'/'+name+'.mtx.gz';p=dest/(name+'.mtx.gz')
 if not p.exists():
  with urllib.request.urlopen(url,timeout=30) as r:b=r.read(16*1024*1024+1)
  assert len(b)<=16*1024*1024;p.write_bytes(b)
 b=p.read_bytes();raw=gzip.decompress(b);(dest/(name+'.mtx')).write_bytes(raw);out.append(dict(name=name,url=url,gzipSHA=hashlib.sha256(b).hexdigest(),wireSHA=hashlib.sha256(raw).hexdigest(),gzipBytes=len(b),wireBytes=len(raw),header=raw.splitlines()[0].decode()))
print(json.dumps(out,separators=(',',':')))
