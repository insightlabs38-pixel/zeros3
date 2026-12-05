import csv,statistics as s
from pathlib import Path
out=csv.writer(__import__("sys").stdout,delimiter="\t",lineterminator="\n")
out.writerow(["family","pairs","stock_ns","reader_ns","median_ratio","min_ratio","max_ratio","stock_B","reader_B","stock_allocs","reader_allocs","hits","writes","plan"])
for f in ("df32","text-wide"):
    p=[]
    for i in range(1,4):
        got=[]
        for m in ("stock","reader"):
            raw=Path(f"raw/warm-{f}-{m}-{i}.txt").read_text()
            assert raw.splitlines()[-1]=="PASS"
            rows=[line.split("MA63WARM ",1)[1] for line in raw.splitlines() if "MA63WARM " in line]
            assert len(rows)==1
            row=dict(x.split("=",1) for x in rows[0].split())
            assert row["family"]==f
            got.append(row)
        a,b=got
        assert all(a[k]==b[k] for k in ("plan","hits","writes")),(f,i,a,b)
        p.append(got)
    r=[int(b["ns"])/int(a["ns"]) for a,b in p]
    med=lambda j,k:s.median(int(x[j][k]) for x in p)
    out.writerow([f,len(p),med(0,"ns"),med(1,"ns"),*(round(v,4) for v in (s.median(r),min(r),max(r))),med(0,"bytes"),med(1,"bytes"),med(0,"allocs"),med(1,"allocs"),a["hits"],a["writes"],a["plan"]])
