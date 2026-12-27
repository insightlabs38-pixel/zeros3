import hashlib,json,tarfile,urllib.request,pathlib,email,sys
root=pathlib.Path(__file__).parent; out=root/'sdists';out.mkdir(exist_ok=True)
rows=[]
for name,ver in [('donfig','0.8.1.post1'),('typing_extensions','4.16.0'),('zarr','3.5.0'),('requests','2.32.5'),('packaging','25.0'),('click','8.2.1'),('six','1.17.0'),('asttokens','3.0.0'),('beautifulsoup4','4.13.4')]:
 try:
  with urllib.request.urlopen(f'https://pypi.org/pypi/{name}/{ver}/json',timeout=20) as f: j=json.load(f)
  v=next(x for x in j['urls'] if x['packagetype']=='sdist' and x['filename'].endswith('.tar.gz'))
  if v['size']>10_000_000:raise ValueError('fixture exceeds planned size')
  f=out/v['filename']
  if not f.exists():
   with urllib.request.urlopen(v['url'],timeout=30) as r:f.write_bytes(r.read())
  assert hashlib.sha256(f.read_bytes()).hexdigest()==v['digests']['sha256']
  with tarfile.open(f) as t:
   cand=[x for x in t.getmembers() if x.isfile() and len(x.name.split('/'))==2 and x.name.endswith('/PKG-INFO')]
   assert len(cand)==1
   b=t.extractfile(cand[0]).read(); m=email.message_from_bytes(b)
  row=dict(name=name,version=ver,file=f.name,url=v['url'],sha256=v['digests']['sha256'],bytes=f.stat().st_size,metadata_sha256=hashlib.sha256(b).hexdigest(),metadata_bytes=len(b),metadata_version=m['Metadata-Version'],dynamic=m.get_all('Dynamic',[]),requires_python=m['Requires-Python'],requires_dist=m.get_all('Requires-Dist',[]))
  rows.append(row);print(json.dumps(row),flush=True)
 except Exception as e: print(name,ver,repr(e),file=sys.stderr)
(root/'manifest.json').write_text(json.dumps(rows,indent=2)+'\n')
if len(rows)<6:sys.exit(1)
