import pathlib,sys,urllib.request,json,hashlib,zipfile
d=pathlib.Path(sys.argv[1]);d.mkdir(exist_ok=True);vendor=d/'vendor';vendor.mkdir(exist_ok=True);manifest=pathlib.Path(__file__).parent/'out/wheels.json'
if manifest.exists():items=json.loads(manifest.read_text())
else:
 items=[]
 for p,v in [('eccodeslib','2.50.2.38'),('eckitlib','2.5.1.38'),('eccodes','2.51.0'),('findlibs','0.1.5')]:
  q=json.load(urllib.request.urlopen(f'https://pypi.org/pypi/{p}/{v}/json',timeout=30))
  f=next(x for x in q['urls'] if ('cp312-cp312-manylinux_2_28_x86_64' in x['filename']) or 'py3-none-any' in x['filename'])
  items.append(dict(project=p,version=v,file=f['filename'],url=f['url'],sha=f['digests']['sha256'],size=f['size']))
 manifest.write_text(json.dumps(items,separators=(',',':'))+'\n')
for x in items:
 p=d/x['file']
 if not p.is_file():
  with urllib.request.urlopen(x['url'],timeout=60) as r,p.open('wb') as w:
   while b:=r.read(1<<20):w.write(b)
 b=p.read_bytes();assert len(b)==x['size'] and hashlib.sha256(b).hexdigest()==x['sha']
 with zipfile.ZipFile(p) as z:z.extractall(vendor)
 print(x['project'],x['version'],x['size'],x['sha'])
