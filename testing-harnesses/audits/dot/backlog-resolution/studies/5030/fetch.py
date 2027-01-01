import hashlib,json,pathlib,urllib.request
root=pathlib.Path(__file__).resolve().parents[2]; out=root/'fixtures/tar5030';out.mkdir(exist_ok=True)
# Three independent actual package release histories, chosen before measurements.
for project, versions in [('botocore',['1.34.100','1.34.101','1.34.102']),('numpy',['2.1.0','2.1.1','2.1.2']),('Pillow',['11.0.0','11.1.0','11.2.1'])]:
 for v in versions:
  u=f'https://pypi.org/pypi/{project}/{v}/json'
  meta=json.load(urllib.request.urlopen(u,timeout=40))
  x=next(x for x in meta['urls'] if x['packagetype']=='sdist' and x['filename'].endswith('.tar.gz'))
  p=out/(project.lower()+'-'+v+'.tar.gz')
  if not p.exists(): p.write_bytes(urllib.request.urlopen(x['url'],timeout=90).read())
  b=p.read_bytes(); h=hashlib.sha256(b).hexdigest(); assert h==x['digests']['sha256'] and len(b)==x['size']
  print(json.dumps({'project':project,'version':v,'file':p.name,'size':len(b),'sha256':h,'url':x['url'],'metadata':u},sort_keys=True),flush=True)
