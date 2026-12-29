import pathlib,sys,json,hashlib,urllib.request,concurrent.futures,subprocess,os
root=pathlib.Path(sys.argv[1]);binary=sys.argv[2];root.mkdir(parents=True,exist_ok=True)
versions=[f'1.4.{i}' for i in range(20,55)]+[f'2.0.{i}' for i in range(41)]
def get(v):
 url=f'https://pypi.org/pypi/SQLAlchemy/{v}/json'
 try:
  with urllib.request.urlopen(url,timeout=45) as f:d=json.load(f)
 except urllib.error.HTTPError as e:
  if e.code==404:return {'version':v,'unavailable':True,'source':url}
  raise
 files=[x for x in d['urls'] if x['filename'].endswith('.whl') and not x.get('yanked')]
 if not files:return {'version':v,'unavailable':True,'source':url}
 def key(x):
  fn=x['filename'].lower()
  return (0 if fn.endswith('-py3-none-any.whl') else 1 if 'cp311' in fn and 'manylinux' in fn and 'x86_64' in fn else 2 if 'manylinux' in fn and 'x86_64' in fn else 3,fn)
 x=min(files,key=key);p=root/x['filename']
 b=urllib.request.urlopen(x['url'],timeout=90).read()
 got=hashlib.sha256(b).hexdigest();assert got==x['digests']['sha256'] and len(b)==x['size']
 p.write_bytes(b)
 try:out=json.loads(subprocess.check_output([binary,str(p)]))
 finally:p.unlink()
 assert out['Artifact']==got
 return {'version':v,'file':p.name,'bytes':x['size'],'sha256':got,'url':x['url'],'source':url,'uploaded':x['upload_time_iso_8601'],'release_first_upload':min(z['upload_time_iso_8601'] for z in d['urls']),'result':out}
with concurrent.futures.ThreadPoolExecutor(max_workers=3) as pool:rows=list(pool.map(get,versions))
rows.sort(key=lambda x:(x.get('release_first_upload','~'),x['version']))
print(json.dumps(rows,separators=(',',':'),sort_keys=True))
