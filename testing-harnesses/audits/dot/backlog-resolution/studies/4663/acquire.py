import pathlib,sys,json,hashlib,urllib.request,subprocess,lzma
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);idx=root/'Packages.xz';h='cc6b395ef19c5383acbf6daa974e55b87a57284a5cde41d3fe843a40a0fbe10f'
if not idx.exists():idx.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/dists/trixie/contrib/binary-amd64/by-hash/SHA256/'+h,timeout=20).read())
assert hashlib.sha256(idx.read_bytes()).hexdigest()==h
wanted=['zfsutils-linux','libnvpair3linux','libuutil3linux','libzfs6linux','libzpool6linux'];rows=[]
for s in lzma.decompress(idx.read_bytes()).decode().split('\n\n'):
 d={line.split(': ',1)[0]:line.split(': ',1)[1] for line in s.splitlines() if ': ' in line and not line.startswith(' ')};name=d.get('Package')
 if name not in wanted:continue
 assert d['Version']=='2.3.9-0+deb13u1';p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+d['Filename'],timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==d['SHA256'];subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(package=name,version=d['Version'],path=d['Filename'],sha=d['SHA256'],bytes=p.stat().st_size))
assert set(x['package'] for x in rows)==set(wanted)
print(json.dumps(dict(indexSHA=h,packages=rows),separators=(',',':')))
