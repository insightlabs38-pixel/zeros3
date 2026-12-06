"""Summarize stage and native benchmark samples; no ranking by single run."""
import collections, re, sys, statistics, csv
d=collections.defaultdict(list)
for fn in sys.argv[1:]:
    for l in open(fn):
        m=re.match(r"BenchmarkMA119(\w+)/([^/]+)/([^\t ]+)\s+\d+\s+(\d+(?:\.\d+)?) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
        if m:
            c,f,v,n,b,a=m.groups()
            d[c,f,v].append((float(n),int(b),int(a)))
w=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
w.writerow(("stage","file","variant","samples","time_ns","B","allocs","time_ratio","B_ratio","alloc_ratio"))
for (c,f,k),rows in sorted(d.items()):
    base="full-stock" if c=="Census" else k.split("-")[0]+"-stock" if c=="Routes" else "stock"
    if (c,f,base) not in d:continue
    s=list(map(statistics.median,zip(*rows)))
    r=list(map(statistics.median,zip(*d[c,f,base])))
    w.writerow((c,f,k,len(rows),*s,*(f"{a/b:.5f}" if b else "-" for a,b in zip(s,r))))
