import pathlib,sys,json,hashlib,urllib.request,subprocess
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);items=[
('e2fsprogs','pool/main/e/e2fsprogs/e2fsprogs_1.47.2-3+b12_amd64.deb','e9e638eb3e22b5f14d01ce0b28aa512a5a22fcc0e70d1c733444579b67ea236b'),
('libcom-err2','pool/main/e/e2fsprogs/libcom-err2_1.47.2-3+b12_amd64.deb','bd43e020b8fed399db3eebf098111f10fba4c436fff99ccad72cc7e27c9764ec'),
('libss2','pool/main/e/e2fsprogs/libss2_1.47.2-3+b12_amd64.deb','c5d38d71984c1bf774c1254238636e605fc4e0dc24d853f709921eb740327f4a')]
rows=[]
for name,path,h in items:
 p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h;subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(name=name,path=path,sha=h,bytes=p.stat().st_size))
print(json.dumps(rows,separators=(',',':')))
