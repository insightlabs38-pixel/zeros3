import urllib.request,json,hashlib,concurrent.futures
from pathlib import Path
repo='insightlabs38-pixel/zeros3';rev='9df15d5785cf8b538df4eba2d986efd1df62c1fb';dest=Path('owner247')
paths=[('zeros3.go','zeros3.go'),('zeros3_df45_test.go','zeros3_df45_test.go')]
for n in range(244,248):
 for k in ('IDEAS','README'):
  paths.append((f'testing-harnesses/deep-frontier/DF{n}/{k}.md',f'handoffs/DF{n}-{k}.md'))
def read(x):
 p,out=x
 a=json.load(urllib.request.urlopen('https://api.github.com/repos/'+repo+'/contents/'+p+'?ref='+rev,timeout=30))
 b=urllib.request.urlopen('https://raw.githubusercontent.com/'+repo+'/'+rev+'/'+p,timeout=90).read()
 assert len(b)==a['size'] and hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==a['sha'],p
 q=dest/out;q.parent.mkdir(parents=True,exist_ok=True);q.write_bytes(b)
 return dict(path=p,local=out,git_blob=a['sha'],sha256=hashlib.sha256(b).hexdigest(),bytes=len(b))
print(json.dumps(dict(owner=rev)),flush=True)
with concurrent.futures.ThreadPoolExecutor(max_workers=5) as ex:
 for x in ex.map(read,paths):print(json.dumps(x,sort_keys=True),flush=True)
