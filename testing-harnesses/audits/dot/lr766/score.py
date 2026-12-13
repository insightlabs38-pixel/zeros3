from pathlib import Path
import csv,sys,json
sys.path.insert(0,str(Path('lr736').resolve()))
from measure import greedy,exact,selftest
selftest()
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow('fixture refs groups maxgroup cap stock_reads stock_bytes size_reads size_bytes oracle_groups oracle_group_bytes_saved'.split())
for p in map(Path,sys.argv[1:]):
 d=json.loads(p.read_text());seq=d['Seq'];lens=d['Lens'];gs=d['GroupRefs']
 assert sum(gs)==len(seq)
 for z in d['Stock']:
  cap=z['Budget'];base=greedy(seq,lens,cap);assert base==(z['Reads'],z['Bytes'])
  alt=greedy(seq,lens,cap,True)
  bounded=0;wins=0;start=0
  for n in gs:
   g=seq[start:start+n];start+=n
   if n>210:continue
   keys=list(dict.fromkeys(g))
   if len(keys)>32:continue
   if len(keys)==len(g):
    bounded+=1;continue
   index={c:k for k,c in enumerate(keys)}
   e=exact([index[c] for c in g],[lens[c] for c in keys],cap,True,4096)
   if e is None:continue
   bounded+=1;gbase=greedy(g,lens,cap)[1]
   assert e<=gbase;wins+=gbase-e
  w.writerow([p.stem,len(seq),len(gs),max(gs),cap,*base,*alt,bounded,wins])
