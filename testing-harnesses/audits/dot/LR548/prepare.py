from pathlib import Path
import hashlib,sys,zipfile
src,out=map(Path,sys.argv[1:])
names=("zeros3.go","zeros3_test.go","README.md","docs/OPERATIONS.md")
for rev in range(3):
 target=out/f"rev{rev}.zip"
 with zipfile.ZipFile(target,"w",zipfile.ZIP_DEFLATED,compresslevel=6) as z:
  for i,n in enumerate(names):
   item=zipfile.ZipInfo(n,(2026,12,1,0,0,0))
   item.external_attr=0o100644<<16
   z.writestr(item,(src/f"rev{rev}-file{i}").read_bytes(),zipfile.ZIP_DEFLATED,compresslevel=6)
 with zipfile.ZipFile(target) as z:
  for i,n in enumerate(names):
   assert z.read(n)==(src/f"rev{rev}-file{i}").read_bytes()
 b=target.read_bytes()
 print(rev,len(b),hashlib.sha256(b).hexdigest())
