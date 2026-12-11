import collections,re,statistics,sys
d=collections.defaultdict(dict)
for line in open(sys.argv[1]):
    x=dict(re.findall(r"(\w+)=([\w-]+)",line))
    if "fd_cap" not in x:continue
    k=x["lane"],int(x["fd_cap"]),int(x["pair"])
    m=x["borrow"]
    assert m not in d[k]
    d[k][m]=x
assert len(d)==36 and all(len(v)==2 for v in d.values())
for lane in sorted({k[:2] for k in d}):
    for f in ("opens","loans","mismatch","alloc","cpu","wall","wire","gets"):
        a=[int(d[*lane,i]["false"][f]) for i in range(6)]
        b=[int(d[*lane,i]["true"][f]) for i in range(6)]
        ratio=[y/x for x,y in zip(a,b) if x]
        print(*lane,f,statistics.median(a),statistics.median(b),tuple(round(fn(ratio),3) for fn in (min,statistics.median,max)) if ratio else None,sum(y<x for x,y in zip(a,b)))
