"""Paired wall and actual process CPU, and native larger-budget/guarded shape controls."""
import csv,re,statistics as s,sys
from pathlib import Path
def sample(path):
    lines=Path(path).read_text().splitlines()
    assert lines[-1]=="PASS",(path,lines[-8:])
    d={}
    for tag in ("MA65NATIVE","LR41INDEX","LR41PHASE"):
        line=next((x.split(tag+" ",1)[1] for x in lines if tag+" " in x),None)
        if line:d.update(re.findall(r"(\w+)=([^ ]+)",line))
    return d
keys=("family","procs","changes","applied","bridges","retired","written","prepared","batches","scheduled","read_calls","read_B","records","record_B","samples","schedule","plan","rec","union")
def chk(a,b):
    assert all(a[k]==b[k] for k in keys),(a,b)
    assert sum(int(a[k]) for k in ("builds","hits","joins"))==sum(int(b[k]) for k in ("builds","hits","joins"))
def med(z):return round(s.median(z),5)
def ratio(p,key):
    q=[int(b[key])/int(a[key]) for a,b in p]
    return med(q),round(min(q),5),round(max(q),5)
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
mode=sys.argv[1]
if mode=="cpu":
    o.writerow(("family","pairs","stock_cpu_ns","future_cpu_ns","cpu_ratio","cpu_min","cpu_max","wall_ratio","wall_min","wall_max","stock_alloc_B","future_alloc_B","stock_builds","future_builds","union","advice_full_match_pairs","record"))
    for f in ("text-wide","ladder-wide","binary-wide"):
        p=[]
        for i in range(1,6):
            a,b=(sample(f"raw/cpu-{f}-{m}-{i}.txt") for m in ("stock","future"))
            chk(a,b);assert int(a["cpu_ns"])>0 and int(b["cpu_ns"])>0
            assert int(a["budget"])==int(b["budget"])==50331648
            p.append((a,b))
        n=lambda j,k:s.median(int(x[j][k]) for x in p)
        matches=sum(d["valid"]=="true" and d["remaining"]=="0" for _,d in p)
        o.writerow((f,len(p),n(0,"cpu_ns"),n(1,"cpu_ns"),*ratio(p,"cpu_ns"),*ratio(p,"ns"),n(0,"alloc_B"),n(1,"alloc_B"),n(0,"builds"),n(1,"builds"),n(0,"union"),matches,p[0][0]["rec"]))
elif mode=="bounds":
    o.writerow(("family","variant","budget_B","builds","build_B","union","alloc_B","plan","record"))
    for f in ("df32","text-wide","ladder-wide","binary-wide","fanout"):
        incumbent=sample(f"raw/calibrate-{f}.txt")
        keys_=[("stock48",f"raw/calibrate-{f}.txt"),("guarded48",f"raw/native-guarded-{f}.txt")]
        if f in ("text-wide","ladder-wide","binary-wide"):keys_.insert(1,("stock96",f"raw/budget-{f}.txt"))
        if f!="df32":keys_.insert(1,("future48",f"raw/calibrate-future-{f}.txt"))
        for v,path in keys_:
            a=sample(path);chk(incumbent,a)
            cap=int(a.get("budget",50331648))
            assert cap==(100663296 if v=="stock96" else 50331648)
            o.writerow((f,v,cap,*[a[k] for k in ("builds","build_B","union","alloc_B","plan","rec")]))
else:raise ValueError(mode)
