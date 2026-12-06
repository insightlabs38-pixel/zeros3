"""Extract interleaved A/A and A/B totals and native per-case medians."""
import collections,csv,re,sys,statistics
from pathlib import Path
p=Path(sys.argv[1]);lane=sys.argv[2]
out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
if lane=="cpu":
    out.writerow(("pair","variant","base_user","candidate_user","user_ratio","base_cpu","candidate_cpu","cpu_ratio","base_wall","candidate_wall"))
    d={}
    for f in p.glob("*.cpu"):
        i,k=f.stem.split("-",1)
        l=p/(f.stem+".log")
        q=f.read_text().split()
        if len(q)==3 and l.exists() and l.read_text().strip().endswith("\nPASS"):
            d[int(i)]=(k,*map(float,q))
    for i in range(0,10,2):
        if i not in d or i+1 not in d:continue
        a,b=d[i],d[i+1]
        if a[0]!="rebased":a,b=b,a
        out.writerow((i//2,"A/A" if b[0]=="rebased" else b[0],a[2],b[2],b[2]/a[2],a[2]+a[3],b[2]+b[3],(b[2]+b[3])/(a[2]+a[3]),a[1],b[1]))
else:
    out.writerow(("operation","file","variant","samples","median_ns","median_B","median_allocs","ns_ratio","B_ratio","alloc_ratio"))
    d=collections.defaultdict(list)
    for f in p.glob("*.log"):
        k=f.stem.split("-",1)[1]
        t=f.read_text()
        if not t.strip().endswith("\nPASS"):continue
        for l in t.splitlines():
            m=re.match(r"BenchmarkMA100NativeManaged/(\w+)/([^\t ]+)\s+\d+\s+(\d+) ns/op\s+(\d+) B/op\s+(\d+) allocs/op",l)
            if m:
                op,b,n,a,c=m.groups();d[op,b,k].append((int(n),int(a),int(c)))
    for (op,f,k),v in sorted(d.items()):
        b=d.get((op,f,"rebased"))
        if not b:continue
        now=list(map(statistics.median,zip(*v)))
        before=list(map(statistics.median,zip(*b)))
        out.writerow((op,f,k,len(v),*now,*(f"{a/b:.6f}" if b else "-" for a,b in zip(now,before))))
