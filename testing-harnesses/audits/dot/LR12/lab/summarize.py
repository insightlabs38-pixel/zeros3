from pathlib import Path
import csv
from collections import defaultdict
from math import ceil
from statistics import median
import sys

paths=sys.argv[1:]
wire={}; variants={}; rec=[]; fall=[]; timing=defaultdict(dict)
modes=['JSON','gzip1','raw','prefix','basis']
fams=[]
for p in paths:
    lines=Path(p).read_text().splitlines()
    assert 'PASS' in lines and 'FAIL' not in lines,p
    for r in csv.reader(lines):
        if not r: continue
        if r[0]=='WIRE':
            fam=r[1]; width,m,n,held,batches,req,res,cold,enc,dec,rtt=map(int,r[2:])
            key=fam,width,m
            assert key not in wire
            wire[key]=(n,held,batches,req,res,cold,enc,dec,rtt)
            if fam not in fams:fams.append(fam)
        elif r[0]=='TIME':
            fam=r[1]; width,rep,m,n,nbytes,enc,dec,rtt=map(int,r[2:])
            key=fam,width,m
            assert rep not in timing[key]
            timing[key][rep]=(n,nbytes,enc,dec,rtt)
        elif r[0]=='FALLBACK':
            fall.append(r[1:])
assert len(wire)==len(fams)*15 and set(wire)==set(timing)
def p95(a):
    return sorted(a)[ceil(.95*len(a))-1]
def percent(a,b): return round((a/b-1)*100,3)
for (fam,w,m), bench in wire.items():
    row,held,batches,req,res,cold,enc,dec,rtt=bench
    assert wire[fam,w,0][:3]==bench[:3]
    assert wire[fam,w,0][4:6]==bench[4:6]
    table=timing[fam,w,m]
    assert set(table)==set(range(24 if w==1024 else 7))
    assert len({(v[0],v[1]) for v in table.values()})==1
    data=list(table.values())
    p=p95([a[-1] for a in data])
    variants[fam,w,m]=p
    rtComb=p95([a[2]+a[4] for a in data])
    rec.append([fam,w,modes[m],row,held,batches,req,res,cold,round(median(a[2] for a in data)),round(median(a[3] for a in data)),p,rtComb,*[percent(req,wire[fam,w,cm][3]) for cm in (0,1,2)]])
out=csv.writer(sys.stdout,delimiter='\t',lineterminator='\n')
out.writerow('family width mode rows present batches request_bytes reply_bytes cold_basis_bytes sender_p50_ns decoder_p50_ns signed_p95_ns combined_p95_ns request_pct_vs_json request_pct_vs_gzip request_pct_vs_raw'.split())
out.writerows(rec)
g=csv.writer(sys.stderr,delimiter='\t',lineterminator='\n')
g.writerow('family width stateless raw_vs_gzip_pct prefix_vs_gzip_pct raw_rtt_pct prefix_rtt_pct basis_vs_best_stateless_pct warm_saved_bytes cold_cost_bytes pass_pays_back'.split())
for fam in fams:
    for w in (64,256,1024):
        need=lambda mode:wire[fam,w,mode][3]
        best=min(need(2),need(3))
        chosen=2 if best==need(2) else 3
        # Costs are request bytes per complete target pass. A full cold
        # transfer of the receiver's basis counts once and requires its own RTT.
        benefit=best-need(4)
        cold=wire[fam,w,4][5]
        g.writerow([fam,w,modes[chosen],percent(need(2),need(1)),percent(need(3),need(1)),percent(variants[fam,w,2],variants[fam,w,0]),percent(variants[fam,w,3],variants[fam,w,0]),percent(need(4),best),benefit,cold,ceil(cold/benefit) if benefit>0 else 'never'])
