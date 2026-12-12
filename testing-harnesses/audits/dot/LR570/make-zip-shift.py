"""Rebuild a pinned ZIP with a small leading member inserted in two revisions."""
from pathlib import Path
import hashlib,sys,zipfile
source,target=Path(sys.argv[1]),Path(sys.argv[2])
target.mkdir(parents=True,exist_ok=True)
with zipfile.ZipFile(source) as z:
 source_members=[(i.filename,z.read(i)) for i in z.infolist() if not i.is_dir()]
def item(z,name,payload):
 d=zipfile.ZipInfo(name,(2020,5,15,12,0,0))
 d.compress_type=zipfile.ZIP_DEFLATED
 d.create_system=3
 d.external_attr=0o644<<16
 z.writestr(d,payload,compress_type=zipfile.ZIP_DEFLATED,compresslevel=6)
for i,n in enumerate((0,277,829)):
 p=target/f'rev{i}.zip'
 if p.exists(): raise SystemExit("refuse to replace a fixture")
 with zipfile.ZipFile(p,'w') as z:
  if n:item(z,"first-ordinary-entry.txt",hashlib.shake_256(str(i).encode()).digest(n).hex().encode())
  for name,v in source_members:item(z,name,v)
 with zipfile.ZipFile(p) as z:
  assert z.testzip() is None
  for name,v in source_members:assert z.read(name)==v
