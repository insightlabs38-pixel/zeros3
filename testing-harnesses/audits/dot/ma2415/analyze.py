import collections,pathlib,statistics,sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
r=collections.defaultdict(dict)
allsha=set()
keys=("writer_acquire_p95_ns","writer_acquire_p99_ns","writer_over_100us","writer_dispatch_p95_ns","writer_scheduled_p95_ns","list_scheduled_p95_ns","mean_collection_ns")
for l in p.read_text().splitlines():
    if 'MA2415 row ' not in l:continue
    d=dict(x.split('=',1) for x in l.split('MA2415 row ',1)[1].split())
    k=int(d['interval_ms']),int(d['mode'])
    rep=int(d['rep'])
    assert rep not in r[k]
    r[k][rep]=tuple(int(d[v]) for v in keys)
    allsha.add(d['sha'])
assert len(allsha)==1
assert set(r)=={(i,m) for i in (13,42) for m in (-1,0,1,2)} and all(set(z)=={0,1,2} for z in r.values())
print('interval_ms,mode,'+','.join(keys))
for k,vals in sorted(r.items()):
    print(*k,*(int(statistics.median(v)) for v in zip(*vals.values())),sep=',')
