"""Pinned Debian package acquisition using previously independently verified signed index."""
import pathlib,hashlib,sys,urllib.request,subprocess,json
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);sha=lambda p:hashlib.sha256(p.read_bytes()).hexdigest()
items=[
 ('ntfs','pool/main/n/ntfs-3g/ntfs-3g_2022.10.3-5+deb13u3_amd64.deb','2e2f42d3051f5ddd6f5c0d449543f23fc0e3fc4631a8a82207dfaab9213bdfaa'),
 ('libntfs','pool/main/n/ntfs-3g/libntfs-3g89t64_2022.10.3-5+deb13u3_amd64.deb','eac375d5e7b0c0a4bfba7f228218e61296362bd19f2851a48f292ec417a6d690'),
 ('f2fs','pool/main/f/f2fs-tools/f2fs-tools_1.16.0-1.1+b1_amd64.deb','2470227305f92e0399147bd5f74a4b1c423d081a61ce705c0e689f2b408ead9e')]
rows=[]
for name,path,h in items:
 p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
 assert sha(p)==h,(name,sha(p));subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(name=name,path=path,sha=h,bytes=p.stat().st_size))
print(json.dumps(rows,separators=(',',':')))
