"""Original pinned XFS normal and bigtime public source and independent reader."""
import pathlib,sys,json,hashlib,urllib.request,zipfile
root=pathlib.Path(sys.argv[1]);root.mkdir(exist_ok=True);rev='3e38f3709e2389831ad9b3d75e81837c71460779'
items=[('xfs.raw','3c44527ec3f55e78ee907c60b00b2f920c2057df'),('xfs-bigtime.raw','25cad76ba02f85431638580bcaf5bd5802d1dec7')]
rows=[]
for name,blob in items:
 p=root/name
 if not p.exists():p.write_bytes(urllib.request.urlopen(f'https://raw.githubusercontent.com/log2timeline/dfvfs/{rev}/test_data/{name}',timeout=40).read())
 b=p.read_bytes();assert hashlib.sha1(b'blob '+str(len(b)).encode()+b'\0'+b).hexdigest()==blob;rows.append(dict(file=name,blob=blob,bytes=len(b),sha=hashlib.sha256(b).hexdigest(),revision=rev))
u='https://files.pythonhosted.org/packages/5e/a5/97d086ab7652657043709b811ebfe8b26f6767cadf9649548660601ef14b/libfsxfs_python-20260901-cp312-cp312-manylinux2014_x86_64.manylinux_2_17_x86_64.manylinux_2_28_x86_64.whl'
expect='e5cccacdfc215bf3d7e720638540ac04abc4da250a326231ea64837c147c6bcb';p=root/'libfsxfs.whl'
if not p.exists():p.write_bytes(urllib.request.urlopen(u,timeout=30).read())
assert hashlib.sha256(p.read_bytes()).hexdigest()==expect;v=root/'vendor';v.mkdir(exist_ok=True)
with zipfile.ZipFile(p) as z:z.extractall(v)
rows.append(dict(file=p.name,bytes=p.stat().st_size,sha=expect,url=u))
print(json.dumps(rows,separators=(',',':')))
