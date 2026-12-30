"""Pinned official Btrfs producer from previously signature-verified Debian index."""
import pathlib,sys,json,hashlib,urllib.request,subprocess
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);items=[
('btrfs','pool/main/b/btrfs-progs/btrfs-progs_6.14-1_amd64.deb','ae3ab86d467b8b765ea1ea3e264c11a07a6f8a73e6b3df665c787d45b9b3491f'),
('libreiserfs','pool/main/r/reiserfsprogs/libreiserfscore0t64_3.6.27-9_amd64.deb','138245c2abc72dc0428328da0a5991cae176d51b20552a313f566ccbca7f8a98'),
('libext2fs','pool/main/e/e2fsprogs/libext2fs2t64_1.47.2-3+b12_amd64.deb','9f5783fa48239e42260d41846fbc6c8b19c233251063524456096195660eaa09'),('liblzo','pool/main/l/lzo2/liblzo2-2_2.10-3+b1_amd64.deb','f3032201fe2928a87e13f05ce256ff3ac2a7860c7e594dc51ae6d7348a4466ce')]
rows=[]
for name,path,h in items:
 p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h;subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(name=name,path=path,sha=h,bytes=p.stat().st_size))
print(json.dumps(rows,separators=(',',':')))
