"""Check original-wire/CRC/ID equivalence and summarize each paired process."""
import collections,csv,re,statistics,sys
from pathlib import Path
raw,kind,stock=Path(sys.argv[1]),sys.argv[2],sys.argv[3]
base=raw/'stock-exact.log'
def proof(p):
 shot=p.read_text(); assert re.search(r'^PASS$',shot,re.M),p
 return {m.group(1):m.group(2,3) for m in re.finditer(r'MA42 (\S+) .*?tape=(\w+) wire=(\w+)',shot)}
expected=proof(base)
assert len(expected)==5
for f in ([raw/'final-proof.log'] if kind=='final' else (raw/('exact' if kind=='screen' else 'leaf-exact')).glob('*.log')):
 assert proof(f)==expected,f
cases=collections.defaultdict(dict)
for f in (raw/kind).glob('*.log'):
 v,i,l=f.stem.split('.'); sample=f.read_text()
 assert re.search(r'^PASS$',sample,re.M),f
 for row in sample.splitlines():
  if not row.startswith('Benchmark'):continue
  label,n,*m=row.split()
  cases[v,label][int(i),l]=dict(zip(m[1::2],m[::2]))
assert cases
w=csv.writer(sys.stdout)
w.writerow(['variant','benchmark','unit','stock_repeats','candidate_repeats','median_paired_ratio'])
for (v,label),scores in sorted(cases.items()):
 for unit in scores[1,stock]:
  x,y=[[float(scores[i,l][unit]) for i in (1,2,3)] for l in (stock,v)]
  w.writerow([v,label,unit,';'.join(map(str,x)),';'.join(map(str,y)),
              statistics.median(b/a for a,b in zip(x,y)) if min(x)>0 else ''])
