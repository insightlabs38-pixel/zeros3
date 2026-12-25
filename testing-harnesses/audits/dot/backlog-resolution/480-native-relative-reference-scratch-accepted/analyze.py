import pathlib,re,statistics,collections,sys
p=pathlib.Path(sys.argv[1]);d=collections.defaultdict(list);info={}
def ms(v):
 for u,k in [('ns',1e-6),('µs',.001),('ms',1),('s',1000)]:
  if v.endswith(u):return float(v[:-len(u)])*k
for arm,fn in [('stock','stock-panel.txt'),('native','panel.txt')]:
 for l in (p/fn).read_text().splitlines():
  if m:=re.search(r'=== RUN   TestBacklogRelRefs480/(\S+)',l):f=m[1]
  if m:=re.search(r'packs=(\d+) relative_records=(\d+)',l):info[(f,arm)]=tuple(map(int,m.groups()))
  if m:=re.search(r'rep=(\d+) scans=4 alloc=(\d+) mallocs=(\d+) gc_cycles=(\d+) wall=(\S+) heap_initial=(\d+) heap_after=(\d+) heap_idle=(\d+)',l):
   d[(f,arm)].append((int(m[2]),int(m[3]),int(m[4]),ms(m[5]),int(m[6]),int(m[7]),int(m[8])))
for f in dict.fromkeys(k[0] for k in d):
 print(f)
 for arm in ('stock','native'):
  a=d[(f,arm)]
  if a:print(arm,info[(f,arm)],'rep_count',len(a),'median alloc,malloc,gc,wall_ms,heapInitial,heapAfter,heapIdle',*[round(statistics.median(x),3) for x in zip(*a)])
