import json,sys,urllib.request,pathlib,hashlib,zipfile,io
root=pathlib.Path(sys.argv[1]);root.mkdir(parents=True,exist_ok=True)
url='https://pypi.org/pypi/pyorc/0.12.0/json'
with urllib.request.urlopen(url,timeout=45)as f:d=json.load(f)
a=[x for x in d['urls']if 'cp312-cp312' in x['filename'] and 'manylinux' in x['filename'] and 'x86_64' in x['filename'] and not x.get('yanked')]
assert a
x=sorted(a,key=lambda y:y['filename'])[0];b=urllib.request.urlopen(x['url'],timeout=90).read()
assert len(b)==x['size'] and hashlib.sha256(b).hexdigest()==x['digests']['sha256']
with zipfile.ZipFile(io.BytesIO(b))as z:
 for f in z.infolist():
  p=pathlib.PurePosixPath(f.filename);assert not p.is_absolute() and '..' not in p.parts
 z.extractall(root)
print(json.dumps({'source':url,'file':x['filename'],'bytes':len(b),'sha':x['digests']['sha256'],'url':x['url']},sort_keys=True,separators=(',',':')))
