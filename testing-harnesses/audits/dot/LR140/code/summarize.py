from pathlib import Path
from statistics import median
import collections,sys
print("cell\tthreshold\treuse\tn\tmedian_us_per_page\theap_per_page\talloc_per_page\tbaseline_us_ratio")
for f in sorted(Path(sys.argv[1]).glob("*.log")):
 g=collections.defaultdict(list)
 for l in f.read_text().splitlines():
  if l.startswith('LR140 '):
   d=dict(v.split("=",1) for v in l.split()[1:])
   g[(int(d['threshold']),d['reuse'])].append(d)
 if not g:continue
 if f.read_text().splitlines()[-1]!="PASS":continue
 assert len({x['oracle'] for a in g.values() for x in a})==1
 ms=lambda rows:median(int(r["ns"])/int(r["calls"])/1000 for r in rows)
 base=ms(g[8,"false"])
 for k,a in sorted(g.items()):
  print(f.stem,*k,len(a),round(ms(a),4),round(median(int(r["heap"])/int(r["calls"]) for r in a),2),round(median(int(r["alloc"])/int(r["calls"]) for r in a),2),round(ms(a)/base,3),sep="\t")
