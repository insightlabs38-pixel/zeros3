import collections,csv,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/bench.log'
groups=collections.defaultdict(list)
for line in p.read_text().splitlines():
    m=re.match(r'^BenchmarkMA2418/(.*?)/(stock|candidate)-\d+\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
    if m: groups[m.group(1),m.group(2)].append(tuple(map(float,m.groups()[2:])))
assert len(groups)==24 and all(len(v)==5 for v in groups.values()),{k:len(v) for k,v in groups.items()}
w=csv.writer(sys.stdout,lineterminator='\n')
w.writerow(('shape','operation','stock_ns','candidate_ns','candidate_ns_ratio','stock_B','candidate_B','stock_allocs','candidate_allocs'))
for k in sorted({k for k,_ in groups}):
    a=tuple(statistics.median(v) for v in zip(*groups[k,'stock']))
    b=tuple(statistics.median(v) for v in zip(*groups[k,'candidate']))
    w.writerow((*k.split('/'),a[0],b[0],round(b[0]/a[0],4),int(a[1]),int(b[1]),int(a[2]),int(b[2])))
