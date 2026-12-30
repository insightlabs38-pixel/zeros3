import pathlib,sys,urllib.request,json,hashlib,zipfile,subprocess,os
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
url='https://files.pythonhosted.org/packages/87/c2/0928017d85aa76dadb5afe4092eedd37ae68ec5b9cfbe7993e520d705a98/plyvel-1.5.1-cp312-cp312-manylinux_2_17_x86_64.manylinux2014_x86_64.whl'
hx='8b26b09d6ae9c679c877153aa4bd7f763e5e983a61b7c0c955653e7a494b6126';p=root/url.split('/')[-1]
if not p.exists():p.write_bytes(urllib.request.urlopen(url,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==hx
with zipfile.ZipFile(p) as z:z.extractall(root/'lib')
v=subprocess.check_output([sys.executable,'-c','import plyvel;print(plyvel.__version__,plyvel.__leveldb_version__)'],env=dict(os.environ,PYTHONPATH=str((root/'lib').absolute()))).decode().strip()
print(json.dumps(dict(url=url,sha=hx,version=v,bytes=p.stat().st_size),separators=(',',':')))
