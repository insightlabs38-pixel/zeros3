from pathlib import Path
import hashlib,json,sys,zipfile
out=Path(sys.argv[1]);src=Path(sys.argv[2])
inputs=[(Path('/usr/lib/x86_64-linux-gnu/libLLVM-17.so.1'),'llvm17.so',zipfile.ZIP_BZIP2,1),(Path('/usr/lib/x86_64-linux-gnu/libLLVM.so.19.1'),'llvm19.so',zipfile.ZIP_BZIP2,1),(src,'zeros3.go',zipfile.ZIP_DEFLATED,6)]
def sha(p):
 h=hashlib.sha256()
 with p.open('rb') as f:
  while x:=f.read(1<<20):h.update(x)
 return h.hexdigest()
p=out/'llvm-17-19-bzip2.zip'
with zipfile.ZipFile(p,'w',allowZip64=True) as z:
 for path,name,m,lv in inputs:z.write(path,name,compress_type=m,compresslevel=lv)
rows=[]
with zipfile.ZipFile(p) as z:
 assert z.testzip() is None
 for (path,name,m,lv),f in zip(inputs,z.infolist()):
  assert f.filename==name and f.file_size==path.stat().st_size and f.compress_type==m
  rows.append(dict(name=name,source=str(path.name),original_bytes=f.file_size,stored_bytes=f.compress_size,source_sha256=sha(path),method=m,level=lv))
 opaque=sum(r['stored_bytes'] for r in rows if r['method']==12)
 assert opaque>24<<20,opaque
(out/'manifest.json').write_text(json.dumps(dict(name=p.name,archive_bytes=p.stat().st_size,archive_sha256=sha(p),opaque_stored_bytes=opaque,entries=rows),indent=2)+'\n')
print((out/'manifest.json').read_text())
