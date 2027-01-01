import hashlib,json,pathlib,urllib.request
r=pathlib.Path(__file__).resolve().parents[2];p=r/'fixtures/sync5032';p.mkdir(exist_ok=True)
for project,vs in [('pip',['26.2.1','26.2.2']),('setuptools',['80.9.0','80.10.1'])]:
 for version in vs:
  u=f'https://pypi.org/pypi/{project}/{version}/json'
  m=json.load(urllib.request.urlopen(u,timeout=25))
  x=next(x for x in m['urls'] if x['packagetype']=='sdist' and x['filename'].endswith('.tar.gz'))
  target=p/x['filename']
  if not target.exists():target.write_bytes(urllib.request.urlopen(x['url'],timeout=50).read())
  b=target.read_bytes();h=hashlib.sha256(b).hexdigest();assert h==x['digests']['sha256'] and len(b)==x['size']
  print(json.dumps(dict(project=project,version=version,file=target.name,sha256=h,size=len(b),url=x['url'],metadata=u),sort_keys=True),flush=True)
