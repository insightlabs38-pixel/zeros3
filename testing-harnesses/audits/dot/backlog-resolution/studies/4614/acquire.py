"""Original pinned UFS images and signed-index external TSK CLI."""
import pathlib,sys,json,hashlib,urllib.request,subprocess
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rev='3e38f3709e2389831ad9b3d75e81837c71460779';rows=[]
for name,blob in [('ufs1.raw','a4634e21b4859dba3a24837771f5cf99a5d714b5'),('ufs2.raw','6b15a8c79a6f21fe758290e03fd3b3ecfd70667a'),('ufs1_in_mbr.raw','780a7bade3af1aa056f1d1134a8f0d4a49352ae1')]:
 p=root/name
 if not p.exists():p.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/log2timeline/dfvfs/{rev}/test_data/{name}',timeout=30).read())
 b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==blob;rows.append(dict(file=name,blob=blob,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),revision=rev))
items=[
('tsk','pool/main/s/sleuthkit/sleuthkit_4.12.1+dfsg-3_amd64.deb','47df7313141f5dd244ed8777cbf9985925c6b161e38293868deb60ca0f324423'),
('libtsk','pool/main/s/sleuthkit/libtsk19t64_4.12.1+dfsg-3_amd64.deb','b3a5446755ba62f6a54b67946c8653b0ddde070bc53608df8c0b974b26de3be9'),
('libewf','pool/main/libe/libewf/libewf2_20140816-1+b1_amd64.deb','e7c64171e71cf1226b7918cfcb84eb3c64819e5833af1770c6510799e90320da'),
('libvhdi','pool/main/libv/libvhdi/libvhdi1_20240509-2+b1_amd64.deb','e98ad0aa3f084d525b4c1059660e79d47d8ea88e705bfed0e92f6d3a6f955a0a'),
('libvmdk','pool/main/libv/libvmdk/libvmdk1_20240510-1+b1_amd64.deb','59de59843ef26310a3c9b2bde1c409d4d07dbd89841f42d36ba7fb8b6890c6e3'),
('libafflib','pool/main/a/afflib/libafflib0t64_3.7.21-1_amd64.deb','ffff5d1ed5f8e402f8201b95674d8f9dfb118c00da849e06a2fea8ac762d899b'),
('libbfio','pool/main/libb/libbfio/libbfio1_20170123-6+b2_amd64.deb','c64c853f42df88409c54d08b8b43d631fbb25264eee17dc92042538ca73b0715')]
for name,path,h in items:
 p=root/(name+'.deb')
 if not p.exists():p.write_bytes(urllib.request.urlopen('https://deb.debian.org/debian/'+path,timeout=30).read())
 assert hashlib.sha256(p.read_bytes()).hexdigest()==h;subprocess.run(['dpkg-deb','-x',str(p),str(root/'root')],check=True);rows.append(dict(file=p.name,path=path,sha=h,bytes=p.stat().st_size))
print(json.dumps(rows,separators=(',',':')))
