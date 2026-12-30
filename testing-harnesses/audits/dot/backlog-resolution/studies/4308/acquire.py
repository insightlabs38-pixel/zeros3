import pathlib,sys,json,urllib.request,hashlib
p=pathlib.Path(sys.argv[1])/'vendor/pydicom/data';root=pathlib.Path(sys.argv[2]);root.mkdir(exist_ok=True);urls=json.load(open(p/'urls.json'));hashes=json.load(open(p/'hashes.json'));names=[x for x in urls if x.startswith(('MR2_','RG1_','RG3_'))];rows=[]
for name in names:
 url=urls[name];expected=hashes[name];dest=root/name
 if not dest.is_file():
  direct=url.replace('https://github.com/pydicom/pydicom-data/raw/','https://raw.githubusercontent.com/pydicom/pydicom-data/')
  # Pinned public NEMA interoperability fixture, bounded source download.
  with urllib.request.urlopen(direct,timeout=45) as r:data=r.read(64<<20)
  if len(data)>=64<<20:raise ValueError('source exceeds bound')
  assert hashlib.sha256(data).hexdigest()==expected;dest.write_bytes(data)
 data=dest.read_bytes();assert hashlib.sha256(data).hexdigest()==expected;rows.append(dict(file=name,sha=expected,bytes=len(data),source=url))
print(json.dumps(rows,separators=(',',':')))
