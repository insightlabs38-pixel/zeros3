import csv,re,statistics as st
from pathlib import Path
fields=["elapsed_ns","alloc_bytes","mallocs","work","encodes","writes","skips","cache_bytes","files"]
out=csv.writer(__import__("sys").stdout,delimiter="\t",lineterminator="\n")
out.writerow(["family","pairs","stock_ns","core_ns","median_time_ratio","min_time_ratio","max_time_ratio","stock_B","core_B","stock_allocs","core_allocs","stock_writes","core_writes","stock_cache_B","core_cache_B","plan"])
for f in ("df32","text-wide","ladder-wide"):
    pairs=[]
    for i in (1,2,3):
        got=[]
        for m in ("stock","cache-core"):
            raw=Path(f"raw/timing-{f}-{m}-{i}.txt").read_text()
            rows=[line.split("MA63TIMING ",1)[1] for line in raw.splitlines() if "MA63TIMING " in line]
            assert len(rows)==1 and "PASS"==raw.splitlines()[-1],(f,i,m,raw[-300:])
            row=dict(col.split("=",1) for col in rows[0].split())
            assert row["family"]==f
            got.append(row)
        a,b=got
        assert a["plan"]==b["plan"] and a["encodes"]==b["encodes"] and a["work"]==b["work"],(f,i,a,b)
        pairs.append(got)
    ratios=[int(b["elapsed_ns"])/int(a["elapsed_ns"]) for a,b in pairs]
    med=lambda i,k:st.median(int(x[i][k]) for x in pairs)
    out.writerow([f,len(pairs),med(0,"elapsed_ns"),med(1,"elapsed_ns"),*(round(v,4) for v in (st.median(ratios),min(ratios),max(ratios))),med(0,"alloc_bytes"),med(1,"alloc_bytes"),med(0,"mallocs"),med(1,"mallocs"),med(0,"writes"),med(1,"writes"),med(0,"cache_bytes"),med(1,"cache_bytes"),a["plan"]])
