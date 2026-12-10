from collections import defaultdict
from pathlib import Path
m=defaultdict(dict)
for line in (Path(__file__).parent/"raw/matrix.log").read_text().splitlines():
 if "MA903 family=" not in line:continue
 q=dict(x.split("=",1) for x in line.split("MA903 ",1)[1].split())
 m[q["family"],int(q["keep"])][int(q["arm"])]=q
assert len(m)==9
for k,v in sorted(m.items()):
 assert len(v)==3
 ref=int(v[0]["price"])
 print(k,"inc",ref,*[f"{a}={v[a]['price']} delta={int(v[a]['price'])-ref:+d} ({100*(int(v[a]['price'])/ref-1):+.3f}%) objects={v[a]['objects']}" for a in (1,2)])
