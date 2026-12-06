import sys, pathlib,statistics,collections,csv
print("profile\tsegments\tcheckpoint_mode\tworkers\tvariant\tn\tmedian_ms\theap_B\tmallocs\tinflated\tunique_desc")
for f in sorted(pathlib.Path(sys.argv[1]).glob("native-*.log")):
    _,profile,seg,cp,jobs=f.stem.split("-")
    g=collections.defaultdict(list)
    for line in f.read_text().splitlines():
        if line.startswith("MA210 "):
            r=dict(z.split("=",1) for z in line.split()[1:])
            g[r["mode"]].append(r)
    for mode,rows in g.items():
        ms=statistics.median(int(x["ns"]) for x in rows)/1e6
        fields=[statistics.median(int(x[k]) for x in rows) for k in ("heap","alloc","inflated")]
        print(f"{profile}\t{seg}\t{cp}\t{jobs}\t{mode}\t{len(rows)}\t{ms:.4f}\t"+"\t".join(f"{x:g}" for x in fields)+f"\t{len({x['desc'] for x in rows})}")
