"""Calibrate a transparent size-bucket proxy on stock text+ladder; hold binary/fanout out."""
import bisect,csv,statistics as s,sys,collections as c
from pathlib import Path
from replay import read_tape,replay,interval_greedy,fractional

def read(f):
    return [(t,int(a),int(b),int(ns)) for t,a,b,ns in (v.split("\t") for v in Path(f).read_text().splitlines())]
training=("text-wide","ladder-wide")
holdout=("binary-wide","fanout")
def data(f):
    return read(f"raw/capture-{f}.cost.tsv")
byclass=c.defaultdict(list)
bysha=c.defaultdict(list)
for f in training:
    for k,n,slots,ns in data(f):
        byclass[slots].append((n+8*slots,ns))
        bysha[k].append(ns)
assert byclass
classes=sorted((s.median(points[0] for points in rows),s.median(points[1] for points in rows),slots,len(rows)) for slots,rows in byclass.items())
def est(k,footprint):
    # A shape lookup stays fixed for holdouts; per-SHA constants are not trained.
    approx=footprint
    return max(1,int(min(classes,key=lambda x:abs(x[0]-approx))[1]))
o=csv.writer(sys.stdout,delimiter="\t",lineterminator="\n")
mode=sys.argv[1]
if mode=="fit":
    o.writerow(("family","source_role","n","median_observed_ns","median_predicted_ns","median_absolute_rel_error","p90_absolute_rel_error","median_measured_ns_per_resident_MB"))
    for f in training+holdout:
        du=data(f)
        if not du:
            o.writerow((f,"holdout",0,0,0,0,0,0));continue
        real=[t[3] for t in du];pred=[est(k,n+8*slots) for k,n,slots,ns in du]
        error=sorted(abs(a-b)/a for a,b in zip(real,pred))
        rate=[ns*1000000/(n+8*slots) for k,n,slots,ns in du]
        o.writerow((f,"fit" if f in training else "holdout",len(du),s.median(real),s.median(pred),round(s.median(error),4),round(error[int((len(error)-1)*.90)],4),round(s.median(rate),1)))
elif mode=="policy":
    o.writerow(("family","source_role","policy","horizon","predicted_rebuild_ns","builds","build_B","peak_B","union"))
    for f in training+holdout:
        b,seed,sz,tape,(act,bytes_)=read_tape(f"raw/capture-{f}.tape")
        w={k:est(k,n) for k,n in sz.items()}
        total=sum(w[k] for k in tape)
        role="fit" if f in training else "holdout"
        for p in ("lru","gds","fifo-2","future","value","value2"):
            ns,m,br,peak,_=replay(tape,seed,sz,w,b,p,128)
            o.writerow((f,role,p,128,ns,m,br,peak,act["U"]))
        for p in ("density","benefit"):
            ns,m,br,peak,_=interval_greedy(tape,seed,sz,w,b,p)
            o.writerow((f,role,"interval-"+p,len(tape)+1,ns,m,br,peak,act["U"]))
        v,steps,r=fractional(tape,seed,sz,w,b)
        o.writerow((f,role,"fractional-bound",len(tape)+1,f"{float(total-v):.6f}","","",b,act["U"]))
else:raise ValueError(mode)
