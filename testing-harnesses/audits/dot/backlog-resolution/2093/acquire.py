import urllib.request,json,pathlib,hashlib,concurrent.futures
d=pathlib.Path(__file__).parent
ref='eaaea2a8b29182db693a14507e014b138e35c0a3';base='https://api.github.com/repos/insightlabs38-pixel/zeros3'
def get(url):
 with urllib.request.urlopen(urllib.request.Request(url,headers={'User-Agent':'ZeroS3-owner-fixture-check'}),timeout=30) as r:return r.read()
lst=json.loads(get(base+'/contents/testdata/df217?ref='+ref))
sha=next(x['sha'] for x in lst if x['name']=='zarr')
tree=json.loads(get(base+'/git/trees/'+sha+'?recursive=1'))
assert not tree['truncated']
files=[x for x in tree['tree'] if x['type']=='blob']
def fetch(x):
 p=x['path'];u='https://raw.githubusercontent.com/insightlabs38-pixel/zeros3/'+ref+'/testdata/df217/zarr/'+p
 raw=get(u);assert len(raw)==x['size'];assert hashlib.sha1(('blob %d\0'%len(raw)).encode()+raw).hexdigest()==x['sha']
 f=d/'zarr'/p;f.parent.mkdir(parents=True,exist_ok=True);f.write_bytes(raw)
 return dict(path=p,size=len(raw),blob=x['sha'],sha256=hashlib.sha256(raw).hexdigest())
with concurrent.futures.ThreadPoolExecutor(max_workers=4) as pool:rows=list(pool.map(fetch,files))
(d/'fixture-manifest.json').write_text(json.dumps({'ref':ref,'tree':sha,'files':rows},indent=2)+'\n')
print('native owner actual fixture',len(rows),'files',sum(x['size'] for x in rows),'bytes')
