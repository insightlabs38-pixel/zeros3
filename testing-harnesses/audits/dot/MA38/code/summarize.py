"""Summarize independent paired benchmark lanes; input is the raw log folder."""
import csv
import pathlib
import re
import statistics
import sys

files = pathlib.Path(sys.argv[1])
out = pathlib.Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
rows = {}
for path in sorted(files.glob("b-*.log")):
    filename = re.fullmatch(r"b-(\d+)-([a-z-]+)\.log", path.name)
    if not filename:
        continue
    rep, variant = int(filename[1]), filename[2]
    content = path.read_text()
    if "\nPASS\n" not in content:
        raise SystemExit(f"incomplete benchmark file: {path}")
    for line in content.splitlines():
        words = line.split()
        if not words or not words[0].startswith("BenchmarkMA38"):
            continue
        metric = {unit: float(value) for value, unit in zip(words[2::2], words[3::2])}
        row = [int(words[1]), metric["ns/op"], int(metric["B/op"]), int(metric["allocs/op"])]
        key = (words[0], variant, rep)
        if key in rows:
            raise SystemExit(f"duplicated {key}")
        rows[key] = row
with (out/"samples.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(("benchmark","variant","rep","n","ns_per_op","bytes_per_op","alloc_per_op"))
    for k,v in sorted(rows.items()):
        w.writerow([*k,*v])
with (out/"paired.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(("benchmark","variant","reps","base_median_ns","variant_median_ns","paired_median_pct","paired_min_pct","paired_max_pct","base_B","variant_B","base_allocs","variant_allocs"))
    for case,v in sorted({(case,v) for case,v,_ in rows}):
        base="publish-control" if v=="publish" else "stock"
        if v=="jsoncap" and (case,"stock-json-control",1) in rows:
            base="stock-json-control"
        if v in ("stock","stock-json-control","publish-control"):
            continue
        a=[k for k in range(1,6) if (case,v,k) in rows and (case,base,k) in rows]
        if len(a)!=5:
            raise SystemExit(f"expected five pairs: {case}/{v}: {len(a)}")
        b=[rows[case,base,k] for k in a]
        c=[rows[case,v,k] for k in a]
        pct=[100*(alt[1]/stock[1]-1) for stock,alt in zip(b,c)]
        w.writerow([case,v,len(a),statistics.median(x[1] for x in b),statistics.median(x[1] for x in c),
                    *[round(value,2) for value in (statistics.median(pct),min(pct),max(pct))],
                    *[statistics.median(r[j] for r in lane) for j in (2,3) for lane in (b,c)]])
