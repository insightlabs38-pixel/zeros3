from pathlib import Path
import re,collections,sys
p=Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).parent/'raw/matrix.log'
a=collections.defaultdict(list);name='?'
for l in p.read_text().splitlines():
 if m:=re.search(r'FIXTURE (\S+)',l):name=m[1]
 if m:=re.search(r'SCOPE lane=(\S+) mode=(\d+) item=(\d+) plain=(\d+):(\d+) chunks=(\d+):(\d+) stored=(\d+):(\d+)',l):
  lane,mode,*v=m.groups()
  a[name,lane,mode].append(tuple(int(x) for x in v))
for (name,lane,mode),rs in a.items():
 def r(j):
  return sum(v[j+1] for v in rs)/max(1,sum(v[j] for v in rs))
 print(name,lane,mode,len(rs),f'plain={r(1):.4f} chunks={r(3):.4f} stored={r(5):.4f}')
