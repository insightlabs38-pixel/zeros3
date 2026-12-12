import collections, re, statistics, sys
rows = collections.defaultdict(dict)
for ln in open(sys.argv[1]):
    if "MA2101 row " not in ln:
        continue
    v = dict(re.findall(r"(\w+)=([^\s]+)", ln))
    key = v["case"], v["warm"], int(v["rep"])
    mode = int(v["mode"])
    assert mode not in rows[key]
    rows[key][mode] = v
assert len(rows) == 30
print("case\twarm\tmode\tpieces\tbytes ratio\tallocations ratio\twall ratio\twall wins")
for case, warm in sorted({k[:2] for k in rows}):
    sample = [v for k,v in rows.items() if k[:2] == (case,warm)]
    for mode in (1, 4, 5):
        ratios = [[int(s[mode][m])/int(s[0][m]) for s in sample] for m in ("bytes","allocs","wall")]
        print(case,warm,mode,sample[0][0]["pieces"],*(f"{statistics.median(a):.4f}" for a in ratios),sum(r<1 for r in ratios[-1]),sep="\t")
