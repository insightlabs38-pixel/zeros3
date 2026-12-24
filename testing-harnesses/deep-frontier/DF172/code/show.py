import sys, json
for f in sys.argv[1:]:
    for l in open(f):
        if not l.startswith("{"): print(f, l.strip()); continue
        r = json.loads(l); R = r["rows"]
        print(f'{r["tag"]:32} v{r["verify"]} new', " ".join(f'{x["new"]/1e6:.2f}' for x in R), "| chunks", R[-1]["chunks"], "cpu", round(sum(x["cpu"] for x in R), 2), "wall", round(sum(x["wall"] for x in R), 2), "rss", max(x["rss"] for x in R), "du", round(R[-1]["du"] / 1e6, 1))
