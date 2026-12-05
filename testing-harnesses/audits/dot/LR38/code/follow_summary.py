"""Summarize independent window scheduling and packed tag-probe follow-ups."""
from pathlib import Path
import csv
import re
import sys
from statistics import median
R=Path("raw")
def row(path):
    f=R/(path+".txt")
    l=next(x for x in f.read_text().splitlines() if "LR38BLOCK " in x)
    r=dict(re.findall(r"(\w+)=([^\s]+)",l))
    r.update(dict(re.findall(r"(\w+)=([^\s]+)",(R/(path+".rss")).read_text())))
    return r
def record(out,head,rows):
    with (R/(out+".tsv")).open("w",newline="") as f:
        csv.writer(f,delimiter="\t",lineterminator="\n").writerows([head.split(),*rows])
def comp(labels,n):
    a=[];b=[]
    for i in range(1,n+1):
        s,t=(row(label+f"-{i}") for label in labels)
        for k in "sig encodes work verified".split():
            assert s[k]==t[k],(labels,k,s[k],t[k])
        a.append(s);b.append(t)
    r=[int(y["ns"])/int(x["ns"]) for x,y in zip(a,b)]
    med=lambda rows,k: median(int(x[k]) for x in rows)
    return [n,med(a,"ns"),med(b,"ns"),round(median(r),4),round(min(r),4),round(max(r),4),med(a,"alloc"),med(b,"alloc"),med(a,"builds"),med(b,"builds"),med(a,"peak_kib"),med(b,"peak_kib"),a[0]["sig"]]
def main():
    if len(sys.argv)==2 and sys.argv[1]=="schedule":
        a=[]
        for f in ("dense-9","hetero-9"):
            labels=[f"schedule-{f}-{p}" for p in ("65536","1024")]
            a.append([f,*comp(labels,3)])
        record("schedule-pairs","family pairs base_ns candidate_ns paired_ratio min_ratio max_ratio base_alloc candidate_alloc base_builds candidate_builds base_peak_kib candidate_peak_kib graph_sha",a)
    else:
        a=[]
        for f in ("text-wide","binary-wide","group-true"):
            for ctrl in ("plain","interleaved"):
                labels=[f"probe-{f}-{p}" for p in (ctrl,"probe")]
                a.append([f,ctrl,*comp(labels,2)])
        record("probe-pairs","family control pairs base_ns candidate_ns paired_ratio min_ratio max_ratio base_alloc candidate_alloc base_builds candidate_builds base_peak_kib candidate_peak_kib graph_sha",a)
if __name__=="__main__":main()
