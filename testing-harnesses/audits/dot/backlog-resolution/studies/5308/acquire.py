import urllib.request,json,pathlib,hashlib
out=pathlib.Path(__file__).parent/'out';root=pathlib.Path('/tmp/zs-fashion5308');root.mkdir(exist_ok=True)
repo='zalandoresearch/fashion-mnist';catalog=out/'sources.json'
if catalog.exists():old=json.loads(catalog.read_bytes());commit=old['commit']
else:commit=json.load(urllib.request.urlopen(f'https://api.github.com/repos/{repo}/commits/master',timeout=30))['sha'];old=None
rows=[]
for name in ['t10k-images-idx3-ubyte.gz','t10k-labels-idx1-ubyte.gz']:
 url=f'https://raw.githubusercontent.com/{repo}/{commit}/data/fashion/{name}'
 b=urllib.request.urlopen(url,timeout=60).read();(root/name).write_bytes(b)
 rows.append({'name':name,'bytes':len(b),'sha256':hashlib.sha256(b).hexdigest()})
data={'repo':repo,'commit':commit,'files':rows}
if old is not None:assert data==old
catalog.write_text(json.dumps(data,indent=2)+'\n');print(json.dumps(data,indent=2))
