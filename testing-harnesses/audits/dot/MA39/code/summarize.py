"""Parse matched MA39 matrices into reproducible raw and median CSVs."""
import csv
import pathlib
import re
import statistics
import sys

p=pathlib.Path(sys.argv[1])
dest=pathlib.Path(sys.argv[2])
dest.mkdir(parents=True,exist_ok=True)
rows={}
for f in p.glob("b-*.log"):
    name=re.fullmatch(r"b-(collect|sync|tree|zcopy)-(\d+)-(stock|collect|sync|tree|zcopy)\.log",f.name)
    if not name: continue
    r=f.read_text()
    if "\nPASS\n" not in r: raise SystemExit("incomplete "+f.name)
    arm,trial,lane=name.group(1),int(name.group(2)),name.group(3)
    for line in r.splitlines():
        words=line.split()
        if words and words[0].startswith("BenchmarkMA39"):
            m={k:float(v) for v,k in zip(words[2::2],words[3::2])}
            key=(arm,words[0],trial,lane)
            assert key not in rows,key
            rows[key]=int(words[1]),m["ns/op"],int(m["B/op"]),int(m["allocs/op"])
with (dest/"samples.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(["candidate","benchmark","trial","lane","n","ns_per_op","B_per_op","allocs_per_op"])
    for k,v in sorted(rows.items()):w.writerow([*k,*v])
with (dest/"paired.csv").open("w") as f:
    w=csv.writer(f,lineterminator="\n")
    w.writerow(["candidate","benchmark","n_pairs","base_ns","alt_ns","median_change_pct","min_change_pct","max_change_pct","base_B","alt_B","base_alloc","alt_alloc"])
    for arm,case in sorted({k[:2] for k in rows}):
        b=[rows[arm,case,r,"stock"] for r in range(1,6)]
        a=[rows[arm,case,r,arm] for r in range(1,6)]
        delta=[100*(x[1]/y[1]-1) for x,y in zip(a,b)]
        w.writerow([arm,case,5,statistics.median(x[1] for x in b),statistics.median(x[1] for x in a),*[round(x,2) for x in (statistics.median(delta),min(delta),max(delta))],*[statistics.median(x[j] for x in cells) for j in (2,3) for cells in (b,a)]])
