import json,sys,collections,statistics as S
g=collections.defaultdict(list)
for l in open(sys.argv[1]):
    d=json.loads(l); g[d["set"],d["kind"],d["arm"]].append(d)
for k,v in sorted(g.items()):
    m=lambda f:S.median(x[f] for x in v) if v[0][f] is not None else None
    print("%-13s %-7s %-14s files %5d content %6.1f MB wall %5d ms (%s) moved %11d cpu %s stopped %4d grew %9d"%(k+(v[0]["files"],v[0]["bytes"]/1e6,m("wall_ms"),"/".join(str(x["wall_ms"]) for x in v),m("moved"),m("server_cpu_ms"),m("stopped_ms"),m("grew"))))
