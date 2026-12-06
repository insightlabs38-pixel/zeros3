import sys,pathlib,statistics,collections
print("case\tvariant\tn\tmedian_ms\theap_B\talloc\tdict\tobjpages\thistpages\tfile_B\tsha_count")
for f in sorted(pathlib.Path(sys.argv[1]).glob("native*.log")):
    g=collections.defaultdict(list)
    for line in f.read_text().splitlines():
        if line.startswith("MA211 "):
            r=dict(z.split("=",1) for z in line.split()[1:])
            g[r["mode"]].append(r)
    for mode,rows in sorted(g.items()):
        ms=statistics.median(int(x["ns"]) for x in rows)/1e6
        fields=[int(statistics.median(int(x[k]) for x in rows)) for k in ("heap","alloc","dict","objpages","histpages","file")]
        print(f"{f.stem[7:]}\t{mode}\t{len(rows)}\t{ms:.4f}\t"+"\t".join(str(x) for x in fields)+f"\t{len({x['sha'] for x in rows})}")
    if g:
        assert len({r["sha"] for rs in g.values() for r in rs})==1,f
