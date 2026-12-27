from pathlib import Path
from urllib.request import urlopen
import hashlib,sys
p=Path(sys.argv[1]);p.parent.mkdir(parents=True,exist_ok=True)
n=48219;sha='0845078a290b48e3149ab8639966824110a251db4e06fc144c06ebb534af23be'
if not p.exists():
 with urlopen('https://raw.githubusercontent.com/vega/vega-datasets/main/data/seattle-weather.csv',timeout=30) as r:b=r.read(n+1)
 assert len(b)==n and hashlib.sha256(b).hexdigest()==sha;p.write_bytes(b)
assert p.stat().st_size==n and hashlib.sha256(p.read_bytes()).hexdigest()==sha
print(n,sha)
