from collections import defaultdict
from pathlib import Path
from statistics import median
import re
g=defaultdict(lambda:defaultdict(dict))
for l in Path('ma734/raw/matrix.log').read_text().splitlines():
 if ' MA734 cohort=' not in l:continue
 d=dict(re.findall(r'(\w+)=([^ ]+)',l))
 g[(d['cohort'],d['checkpoint'],int(d['page']))][int(d['round'])][int(d['arm'])]=d
print('cohort checkpoint page word/stock replay/stock both/stock both/word both/replay both/wordAlloc')
for k,rounds in g.items():
 assert len(rounds)==9 and all(len(r)==4 for r in rounds.values())
 parts=[]
 for a,b in [(1,0),(2,0),(3,0),(3,1),(3,2)]:
  xs=[int(v[a]['cpu_us'])/int(v[b]['cpu_us']) for v in rounds.values()]
  parts.append(f'{median(xs):.3f}({sum(x<1 for x in xs)}/9)')
 m=[int(v[3]['alloc_B'])/int(v[1]['alloc_B']) for v in rounds.values() if int(v[1]['alloc_B'])>0]
 print(*k,*parts,f'{median(m):.3f}' if m else 'N/A')
