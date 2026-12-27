from urllib.request import urlopen
from pathlib import Path
import hashlib,sys
p=Path(sys.argv[1]);p.mkdir(parents=True,exist_ok=True)
for f,sha,size in [('nyx_small.tar.gz','1eefb443c2de6d9c6f4546bb87e1bde89ae98adb97c860a6065ac3177ecf1127',19124),('castro_sedov_2d_cyl_in_cart_plt00150.tar.gz','8b73a37a0503dba593af65f8bf16dfcc11ac825d671f11e5a364a2dee63c9047',4774285)]:
 q=p/f
 if not q.exists():
  with urlopen('https://yt-project.org/data/'+f,timeout=30) as r:b=r.read(size+1)
  assert len(b)==size and hashlib.sha256(b).hexdigest()==sha;q.write_bytes(b)
 assert q.stat().st_size==size and hashlib.sha256(q.read_bytes()).hexdigest()==sha
 print(f,size,sha)
