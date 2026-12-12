import collections, pathlib, statistics, sys
p=pathlib.Path(sys.argv[1]) if len(sys.argv)>1 else pathlib.Path(__file__).parent/'raw/native.log'
data=collections.defaultdict(dict)
for l in p.read_text().splitlines():
    if 'MA2402 row ' not in l:continue
    q=dict(a.split('=',1) for a in l.split('MA2402 row ',1)[1].split())
    group=data[q['family'],int(q['budget'])]
    key=int(q['rep']),int(q['mode'])
    assert key not in group
    assert int(q['applied'])==3 and int(q['plain'])+int(q['compact'])==int(q['builds'])
    group[key]=q
assert set(data)=={(f,b) for f in ('generated','zstd-source') for b in (24,36,96)}
assert sum(len(x) for x in data.values())==56
print('family,budget,mode,reps,builds,hits,compact_builds,plain_builds,cpu,alloc,peakRSS,pool')
for (f,b),rows in sorted(data.items()):
    n=3 if b==36 else 2
    assert set(rows)=={(r,m) for r in range(n) for m in range(4)}
    assert len({r['sha'] for r in rows.values()})==1
    for m in range(4):
        states={tuple(int(rows[r,m][k]) for k in ('builds','hits','compact','plain')) for r in range(n)}
        assert len(states)==1,(f,b,m,states)
        med=tuple(statistics.median(int(rows[r,m][k])/int(rows[r,0][k]) for r in range(n)) for k in ('cpu','alloc','peakRSS','pooled'))
        print(f,b,m,n,*next(iter(states)),*(f'{x:.5f}' for x in med),sep=',')
