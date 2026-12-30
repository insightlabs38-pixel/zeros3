"""Pinned XFS producer packages from previously verified Debian index."""
import pathlib,sys,json,hashlib,urllib.request,subprocess,os
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True)
items=[('xfsprogs','pool/main/x/xfsprogs/xfsprogs_6.13.0-2+deb13u1_amd64.deb','79e00160bfc45d25a46d2709edd364afb41723d9b96713de8f6c80b6a17f2d74'),('libinih','pool/main/libi/libinih/libinih1_59-1_amd64.deb','22e51939acb45906a57851508290782a2a704fce5208e213e951268b3c799c4a'),('liburcu','pool/main/libu/liburcu/liburcu8t64_0.15.2-2_amd64.deb','bf6d8fe515004a491947c72af8ce2c015c5f9b4e8d024b81952ee8f372d507e9'),('libedit','pool/main/libe/libedit/libedit2_3.1-20250104-1_amd64.deb','b002ea172b9c1e34a67bc497c523c67bb74c3f0a4e98113cb083990a1f1d3bfe')]
rows=[]
for name,path,h in items:
 p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h;subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(name=name,path=path,sha=h,bytes=p.stat().st_size))
print(json.dumps(rows,separators=(',',':')))
