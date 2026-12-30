import pathlib,sys,urllib.request,hashlib,zipfile,subprocess,os,json
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
url='https://files.pythonhosted.org/packages/0d/3e/da0560077b09e964a42c9e4ec735610aaf24e8f010aa46d33c3ef62760e1/duckdb-2.0.1-cp312-abi3-manylinux_2_27_x86_64.manylinux_2_28_x86_64.whl';hx='39ffeb136abed770a496e5592a464f18a07b1543e7ddb1ff6453215e179f1647';p=root/url.split('/')[-1]
if not p.exists():p.write_bytes(urllib.request.urlopen(url,timeout=90).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==hx
with zipfile.ZipFile(p) as z:z.extractall(root/'lib')
v=subprocess.check_output([sys.executable,'-c','import duckdb;print(duckdb.__version__,duckdb.sql("select version()").fetchall()[0][0])'],env=dict(os.environ,PYTHONPATH=str((root/'lib').absolute()))).decode().strip()
print(json.dumps(dict(url=url,sha=hx,version=v,bytes=p.stat().st_size),separators=(',',':')))
