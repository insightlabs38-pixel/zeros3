import pathlib, re, statistics as s, sys
d=pathlib.Path(sys.argv[1])
modes=('base','1','8','32')
row=re.compile(r'^BenchmarkLR90/(\d+)/(\w+)/(\w+)-2\s+\d+\s+(\d+(\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op')
all={}
for mode in modes:
    for cohort in range(1,5):
        f=d/f'bench-{mode}-{cohort}.log'
        vals={}
        for line in f.read_text().splitlines():
            v=row.match(line)
            if v:
                n,kind,op,ns,_,alloc,nt=v.groups()
                k=(int(n),kind,op)
                assert k not in vals
                vals[k]=float(ns),int(alloc),int(nt)
        assert len(vals)==32, (f,len(vals))
        all[mode,cohort]=vals
print("rows shape operation base_ns prefix_ns ck8_ns ck32_ns p/base ck8/base ck32/base  base/p/ck8/ck32 B/op")
for k in sorted(all['base',1]):
    rows=[[all[mode,j][k] for j in range(1,5)] for mode in modes]
    ns=[s.median(row[0] for row in rr) for rr in rows]
    rr=[s.median(a[0]/b[0] for a,b in zip(x,rows[0])) for x in rows[1:]]
    alloc=[s.median(row[1] for row in rr) for rr in rows]
    if k[-1]!='parse':
        assert not any(row[2] for x in rows for row in x)
    print(*k, *(f"{a:.2f}" for a in ns+rr),'/'.join(str(int(a)) for a in alloc))
print("row_count buffer_bytes retained_metadata_B/index (base, prefix, ck8, ck32)")
for n in (512,8192):
    results=[]
    for var in modes:
        lines=[l.split('\t') for l in (d/f'parity-{var}.log').read_text().splitlines() if l.startswith(f"LR90HEAP\t{n}\t")]
        assert len(lines)==5
        assert len({r[4] for r in lines})==1
        results.append(s.median(int(r[5])/int(r[3]) for r in lines))
    print(n,lines[0][4],*(f"{x:.2f}" for x in results))
