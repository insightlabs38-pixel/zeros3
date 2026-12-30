import pathlib,sys,urllib.request,zipfile,hashlib,json
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);name='libfsapfs_python-20261030-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl';url='https://files.pythonhosted.org/packages/b8/9a/df39b8f3125d091f7a7a977478f23b0530778847817b5b7070c541328a39/'+name;h='b60c02f2953d11d959edafcd55269e0eb857df685a4aaf8fc84f793b00133864';p=root/name
if not p.exists():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==h
with zipfile.ZipFile(p) as z:z.extractall(root/'vendor')
print(json.dumps(dict(name=name,url=url,sha=h,bytes=p.stat().st_size),separators=(',',':')))
