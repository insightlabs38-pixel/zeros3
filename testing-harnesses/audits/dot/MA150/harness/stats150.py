import itertools, pathlib, re, statistics as stat, sys
root=pathlib.Path(sys.argv[1])
sets=[
    ('bench.log','BenchmarkMA150',['base','scratch','validation','flat','all'],
     ['short','raw','blocked','mixed','long']),
    ('header-bench.log','BenchmarkMA150HeaderFiles',['with','skip'],
     ['short','raw','blocked','mixed'])
]
for name,bench,modes,shapes in sets:
    if not (root/name).exists():
        continue
    cells={}
    for line in (root/name).read_text().splitlines():
        if not line.startswith(bench+'/'):
            continue
        m=re.match(bench+r'/(\w+)/(\w+)-\d+\s+\d+\s+([\d.]+) ns/op(?:\s+[\d.]+ MB/s)?\s+([\d.]+) B/op\s+([\d.]+) allocs/op$',line)
        assert m,line
        shape,mode,ns,b,alloc=m.groups()
        cells.setdefault((shape,mode),[]).append(tuple(map(float,[ns,b,alloc])))
    assert cells.keys()==set(itertools.product(shapes,modes)),cells.keys()
    assert {len(v) for v in cells.values()}=={4}
    print(name,"shape variant ns/op time/base B/op bytes/base allocs/op")
    for shape in shapes:
        base=cells[shape,modes[0]]
        for mode in modes:
            rows=cells[shape,mode]
            ns,memory,num=map(stat.median,zip(*rows))
            ratio=stat.median(a[0]/b[0] for a,b in zip(rows,base))
            mem=stat.median(a[1]/b[1] for a,b in zip(rows,base))
            print(shape,mode,f"{ns:.0f}",f"{ratio:.3f}",f"{memory:.0f}",f"{mem:.3f}",f"{num:.0f}")
