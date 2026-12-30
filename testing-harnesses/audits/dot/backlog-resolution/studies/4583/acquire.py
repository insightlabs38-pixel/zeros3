"""Pin original dfVFS HFS+ and related container images, plus external reader wheel."""
import pathlib,sys,hashlib,json,urllib.request,zipfile
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rev='3e38f3709e2389831ad9b3d75e81837c71460779'
items=[('hfsplus.raw','2be256cc33b7ac0894ac226e2c1416b05a826af9'),('hfsplus.sparseimage','a7e1d201135780b11998b72dfece67bd5269dbf8'),('hfsplus_zlib.dmg','fd9f55bbda84453c34a51a24235c580218ec1655'),('hfs.raw','71abe047a634aeca6d9b4a3f87669410a7c3d46c')]
rows=[]
for name,blob in items:
 p=root/name
 if not p.exists():p.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/log2timeline/dfvfs/{rev}/test_data/{name}',timeout=30).read())
 b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==blob;rows.append(dict(file=name,blob=blob,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),revision=rev))
u='https://files.pythonhosted.org/packages/d5/c8/9d5dcf042d62381e7622ef4c895134b9740d5979c6c0cf873b6fa8069b37/libfshfs_python-20260922-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl';expect='f67e345d4db3164afc6ab0d4bd31ba2149070852b909c54e5cf3cfd86ae299b3';p=root/'libfshfs.whl'
if not p.exists():p.write_bytes(urllib.request.urlopen(u,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==expect
v=root/'vendor';v.mkdir(exist_ok=True)
with zipfile.ZipFile(p) as z:z.extractall(v)
rows.append(dict(file=p.name,bytes=p.stat().st_size,sha=expect,url=u))
print(json.dumps(rows,separators=(',',':')))
