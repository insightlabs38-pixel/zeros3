"""Extract only the agreed source artifacts; verify externally pinned archive names."""
from pathlib import Path
import hashlib,sys,tarfile
root=Path(sys.argv[1]);out=Path(sys.argv[2])
names=["zeros3.go","zeros3_test.go","README.md","docs/OPERATIONS.md"]
pins=[("df58.tar.gz","da792220ec1425b42bd2203f9610422e2a2f6865"),("df60.tar.gz","d23515514cd7d7b6487be30841201b326770c547"),("df61.tar.gz","c4525522e59d7de5ab7f4be8dc58f009ffb0bf51")]
for k,(archive,pin) in enumerate(pins):
 with tarfile.open(root/archive,"r:gz") as t:
  for i,n in enumerate(names):
   m=t.getmember("zeros3-"+pin+"/"+n)
   assert m.isfile() and 8192<=m.size<8*1024*1024,(archive,n,m.size)
   b=t.extractfile(m).read()
   (out/f"rev{k}-file{i}").write_bytes(b)
   print(k,pin,n,len(b),hashlib.sha256(b).hexdigest())
