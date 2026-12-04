import collections
import pathlib
import re
import statistics
import sys

dest = pathlib.Path(sys.argv[3])
modes = ('v1', 'flat32', 'for', 'ef')
with (dest/'bytes.tsv').open('w') as o:
    print('panel\tvariant\trows\tindex_bytes\tpack_bytes\tindex_change_pct\tpack_change_pct\tavg_row_fetch_bytes\tmax_row_fetch_bytes',file=o)
    base = {}
    for line in open(sys.argv[1]):
        if " BYTES " not in line:
            continue
        name,k,n,ix,pack,read,high = line.split(' BYTES ')[1].split()
        k,n,ix,pack,read,high = map(int, (k,n,ix,pack,read,high))
        if k == 0:
            base[name,n] = ix,pack
        bi,bp = base[name,n]
        rel = lambda v,b: f"{100*(v/b-1):.4f}" if b else '-'
        print(name,modes[k],n,ix,pack,rel(ix,bi),rel(pack,bp),
              f'{read/n:.2f}' if n else '-',high,sep='\t',file=o)
rows = collections.defaultdict(list)
for line in open(sys.argv[2]):
    m = re.match(r'BenchmarkLR2Row/(\w+)/(\d)/(\w+)-4\s+\d+\s+([\d.]+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op',line)
    if m:
        family,k,pattern,ns,bs,alloc = m.groups()
        rows[family,int(k),pattern].append((float(ns),int(bs),int(alloc)))
assert len(rows) == 24
with (dest/'timing.tsv').open('w') as o:
    print('panel\tvariant\tpattern\tmedian_ns\tmin_ns\tmax_ns\tmedian_bytes\tmedian_allocs',file=o)
    for (fam,k,pattern), items in rows.items():
        assert len(items) == 5
        t,bs,alloc = zip(*items)
        print(fam,modes[k],pattern,*[f'{fun(t):.2f}' for fun in (statistics.median,min,max)],statistics.median(bs),statistics.median(alloc),sep='\t',file=o)
