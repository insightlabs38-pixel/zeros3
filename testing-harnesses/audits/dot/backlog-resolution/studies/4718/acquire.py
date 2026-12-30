import pathlib,sys,json,hashlib,urllib.request
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
for a in json.load(open('studies/4718/out/upstream.json')):
 p=root/a['path'];p.parent.mkdir(parents=True,exist_ok=True)
 if not p.exists():p.write_bytes(urllib.request.urlopen(a['url'],timeout=30).read())
 z=p.read_bytes();assert len(z)==a['bytes'] and hashlib.sha256(z).hexdigest()==a['sha']
print('verified pinned upstream source files')
