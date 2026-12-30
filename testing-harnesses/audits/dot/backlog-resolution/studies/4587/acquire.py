import pathlib,sys,hashlib,urllib.request,zipfile,json
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
u='https://files.pythonhosted.org/packages/8c/db/6bd4abfd003b1865a96b1ce80542d44c690e3a452d0d8906bc1fdcf6859a/libmodi_python-20260902-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl'
expect='e9dc9c46c4e8f829576cf10b77cae80da74eee0edc1cceb745e3ab3c1fd81a04';p=root/'libmodi.whl'
if not p.exists():p.write_bytes(urllib.request.urlopen(u,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==expect
v=root/'vendor';v.mkdir(exist_ok=True)
with zipfile.ZipFile(p) as z:z.extractall(v)
print(json.dumps(dict(file=p.name,bytes=p.stat().st_size,sha=expect,url=u),separators=(',',':')))
