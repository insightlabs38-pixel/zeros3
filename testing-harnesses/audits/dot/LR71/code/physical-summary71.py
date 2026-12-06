"""Relate physical archive size to exact RVA correction counts."""
import csv,sys

def rows(path):
    d={}
    for l in open(path):
        a=l.rstrip().split("\t")
        if a[0]!="PHYS": continue
        if a[1]=="family":
            keys=a[1:]
            continue
        d[a[1]]={k:int(v) if v.isdigit() else v for k,v in zip(keys,a[1:])}
    return d

out=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
out.writerow(("family","base_corrected","candidate_corrected","base_layout_B","candidate_layout_B",
              "base_pack_B","candidate_pack_B","change_pct","disk_change_B","base_survivor_B","candidate_survivor_B",
              "base_cold_component_p95","candidate_cold_component_p95","base_unique_records","candidate_unique_records",
              "base_components","candidate_components"))
a=rows(sys.argv[1]);b=rows(sys.argv[2])
for f in sorted(set(a)&set(b)):
    x,y=a[f],b[f]
    out.writerow((f,x["corrected"],y["corrected"],x["layout_B"],y["layout_B"],x["stored_B"],y["stored_B"],
               f"{100*(y['stored_B']/x['stored_B']-1):.6f}",y["disk_B"]-x["disk_B"],
               *(x[k] if j==0 else y[k] for k in ("survivor_B","p95_bytes","records","newest_components") for j in range(2))))
