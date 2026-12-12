import collections,csv,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/bench.log'
g=collections.defaultdict(list)
for line in p.read_text().splitlines():
    m=re.match(r'^BenchmarkMA2421/(.*?)/(stock|direct|hybrid)-\d+\s+\d+\s+([\d.]+) ns/op\s+([\d.]+) lock-ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
    if m:g[m.group(1),m.group(2)].append(tuple(map(float,m.groups()[2:])))
assert len(g)==30 and all(len(v)==5 for v in g.values()),{k:len(v) for k,v in g.items()}
w=csv.writer(sys.stdout,lineterminator='\n')
modes=['stock','direct','hybrid']
w.writerow(('shape','scope',*(f'{m}_{k}' for m in modes for k in ['ns','lock_ns','bytes','allocs']),'hybrid_total_ratio','hybrid_lock_ratio'))
for k in sorted({k for k,_ in g}):
    a=[tuple(statistics.median(v) for v in zip(*g[k,m])) for m in modes]
    w.writerow((*k.split('/'),*(z for m in a for z in m),round(a[2][0]/a[0][0],4),round(a[2][1]/a[0][1],4)))
