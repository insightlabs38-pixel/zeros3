import pathlib, re, statistics as s, sys
d=pathlib.Path(sys.argv[1])
r=re.compile(r'^BenchmarkLR90/(\d+)/mixed/(\w+)-2\s+\d+\s+([\d.]+) ns/op')
grid={}
for v in ('base','direct','8'):
    for j in range(1,5):
        lines=(d/f'ablation-{v}-{j}.log').read_text().splitlines()
        cells={(int(x[1]),x[2]):float(x[3]) for l in lines if (x:=r.match(l))}
        assert len(cells)==12
        grid[v,j]=cells
print("rows operation stock_ns same_loop_rows_ns ck8_ns paired_ck8/stock paired_ck8/same_loop")
for k in sorted(grid['base',1]):
    a,b,c=[[grid[v,j][k] for j in range(1,5)] for v in ('base','direct','8')]
    print(*k,*(f"{x:.3f}" for x in (*map(s.median,(a,b,c)),
          s.median(x/y for x,y in zip(c,a)),s.median(x/y for x,y in zip(c,b)))))
