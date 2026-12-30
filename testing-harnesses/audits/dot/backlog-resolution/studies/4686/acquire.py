import pathlib,sys,urllib.request,hashlib,zipfile,json,subprocess,os
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);items=[
('1.7.5','https://files.pythonhosted.org/packages/66/c5/19ea75c88b91d12da5c6f4bbe2aca633047b6b270fd613d557583d32cc5c/lmdb-1.7.5-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl','f2d9b7e102fcfe5e0cfb3acdebd403eb55ccbe5f7202d8f49d60bdafb1546d1e'),
('3.0.0','https://files.pythonhosted.org/packages/27/7d/dd705b1a10d67ec1923e6800f9cd1e6eebdb1eee12cd4f8f6ba411766be8/lmdb-3.0.0-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl','99dab02837f6254cc045d95cc5df721a2e5c07a6fcf08826d47328e553adcf8e')]
rows=[]
for ver,url,h in items:
 p=root/(ver+'.whl')
 if not p.exists():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h;v=root/ver;v.mkdir(exist_ok=True)
 with zipfile.ZipFile(p) as z:z.extractall(v)
 version=subprocess.check_output([sys.executable,'-c','import lmdb;print(lmdb.__version__,lmdb.version())'],env=dict(os.environ,PYTHONPATH=str(v.absolute()))).decode().strip()
 rows.append(dict(version=ver,url=url,sha=h,bytes=p.stat().st_size,engineVersion=version))
print(json.dumps(dict(rows=rows),separators=(',',':')))
