from pathlib import Path
from urllib.request import urlopen
import hashlib,sys
p=Path(sys.argv[1]);p.parent.mkdir(parents=True,exist_ok=True)
n=5313773;sha='df5907f88abf25ea8a4ead853266f8405b27f43e64bc306be32dc5531d1e7a93'
if not p.exists():
 with urlopen('https://github.com/TileDB-Inc/TileDB-Vector-Search/releases/download/0.0.1/siftsmall.tgz',timeout=30) as r:b=r.read(n+1)
 assert len(b)==n and hashlib.sha256(b).hexdigest()==sha;p.write_bytes(b)
assert p.stat().st_size==n and hashlib.sha256(p.read_bytes()).hexdigest()==sha
print(n,sha)
