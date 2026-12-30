import pathlib,sys,json,hashlib,urllib.request,subprocess
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);path='pool/main/m/makefs/makefs_20190105-3_amd64.deb';h='1dd366157906a6ffc0c55fe68d5ad873a3a6d7c95b2d9fce529684fd65149e69';p=root/'makefs.deb'
if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==h;subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True)
print(json.dumps(dict(file=p.name,path=path,sha=h,bytes=p.stat().st_size),separators=(',',':')))
