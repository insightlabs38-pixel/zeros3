from urllib.request import urlopen
from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
for f,sha,size in [('RT_particles.tar.gz','69f7a96dbc8fad60defc03f1a2e864de4ffbf5d881d7cac2c8727ae317e0a24f',233716),('castro_sod_x_plt00036.tar.gz','3f0a586b41e7b54fa2b3cddd50f9384feb2efe1fe1a815e7348965ae7bf88f78',10038)]:
 q=p/f
 if not q.exists():
  with urlopen('https://yt-project.org/data/'+f,timeout=30) as r:b=r.read(size+1)
  assert len(b)==size and hashlib.sha256(b).hexdigest()==sha;q.write_bytes(b)
 assert q.stat().st_size==size and hashlib.sha256(q.read_bytes()).hexdigest()==sha
 print(f,size,sha)
