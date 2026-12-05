import csv,re,statistics as s
from pathlib import Path
o=csv.writer(__import__("sys").stdout,delimiter="\t",lineterminator="\n")
o.writerow(["case","mode","entry","pairs","stock_ns","variant_ns","median_ratio","min_ratio","max_ratio","state"])
for warm,f in ((True,"cli.tsv"),(False,"cli-cold.tsv")):
    rows=list(csv.DictReader(Path("raw/"+f).open(),delimiter="\t"))
    for n in ("16","640"):
        for v in ("memo-exe","memo-both"):
            pairs=[]
            for i in map(str,range(1,7)):
                a,b=([r for r in rows if (r["case"],r["mode"],r["rep"])==(n,m,i)][0] for m in ("stock",v))
                assert a["reused"]==b["reused"]==str(int(warm)) and a["state"]==b["state"]
                pairs.append((int(a["elapsed_ns"]),int(b["elapsed_ns"])))
            rs=[t/r for r,t in pairs]
            o.writerow([n,v,"hit" if warm else "miss",len(pairs),s.median(r for r,t in pairs),s.median(t for r,t in pairs),*(round(x,4) for x in (s.median(rs),min(rs),max(rs))),a["state"]])
