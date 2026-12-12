import collections,pathlib,re,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/bench.log'
r=collections.defaultdict(list)
for line in p.read_text().splitlines():
    if not line.startswith('BenchmarkMA2412UploadFrontPage/'):continue
    a=line.split()
    m=re.fullmatch(r'BenchmarkMA2412UploadFrontPage/(.+)/([012])-\d+',a[0])
    assert m,line
    d=dict(zip(a[3::2],a[2::2],strict=True))
    r[m.group(1),int(m.group(2))].append(tuple(float(d[k]) for k in ("ns/op","collection-ns/op","B/op","allocs/op")))
names=("flat-first","flat-late","prefix-late","grouped-late","zero")
assert set(r)=={(n,i) for n in names for i in range(3)}
assert all(len(v)==5 for v in r.values())
print("lane,mode,ns,collection_ns,bytes,allocs,total_vs_stock,collect_vs_stock,bytes_vs_stock")
for lane in names:
    med=[tuple(statistics.median(v) for v in zip(*r[lane,i])) for i in range(3)]
    for i,v in enumerate(med):
        print(lane,i,*(f"{n:g}" for n in v),*(f"{n/b:.4f}" if b else "NA" for n,b in zip(v[:3],med[0][:3])),sep=",")
