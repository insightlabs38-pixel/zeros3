from pathlib import Path
import hashlib,json,sys,zipfile
out=Path(sys.argv[1]);g=Path(sys.argv[2]);source=Path(sys.argv[3]);paths=[(source,'zeros3.go',6),(g/'pkg/tool/linux_amd64/compile','compile.bin',1),(g/'pkg/tool/linux_amd64/link','link.bin',9),(Path('/usr/bin/python3.13'),'python.bin',6)]
p=out/'deflate-heavy.zip'
with zipfile.ZipFile(p,'w',allowZip64=True) as z:
 for src,name,lv in paths:z.write(src,name,compress_type=zipfile.ZIP_DEFLATED,compresslevel=lv)
rows=[]
with zipfile.ZipFile(p) as z:
 assert z.testzip() is None
 for (src,name,lv),f in zip(paths,z.infolist()):
  assert f.filename==name and f.file_size==src.stat().st_size
  rows.append(dict(name=name,source=src.name,bytes=f.file_size,compressed=f.compress_size,level=lv,sha256=hashlib.sha256(src.read_bytes()).hexdigest()))
(out/'manifest.json').write_text(json.dumps(dict(name=p.name,bytes=p.stat().st_size,sha256=hashlib.sha256(p.read_bytes()).hexdigest(),entries=rows),indent=2)+'\n');print((out/'manifest.json').read_text())
