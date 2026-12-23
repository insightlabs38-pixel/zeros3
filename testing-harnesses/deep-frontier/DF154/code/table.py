#!/usr/bin/env python3
"""table.py DIR ARM_A ARM_B: every family and scenario both arms ran: allocated KB (mean over epochs, last epoch, after three quiet days),
maintenance CPU s, written KB, peak RSS MB; A > B and B/A, geometric means by scenario"""
import glob,json,math,os,sys
d,a,b=sys.argv[1:4]
def load(f):
    r=[json.loads(l) for l in open(f) if l[0]=="{"]
    if not r or "sum" not in r[-1]: return None
    e=[x for x in r if "epoch" in x]; s=r[-1]
    return [s["mean_auth"]/1e3,e[-2]["auth"]/1e3,e[-1]["auth"]/1e3,s["cpu"],s["wr"]/1e3,e[-1]["hwm_kb"]/1e3],e[-2]["forms"]
rows={}
for f in sorted(glob.glob(f"{d}/{a}-*.json")):
    k=os.path.basename(f)[len(a)+1:-5]; g=f"{d}/{b}-{k}.json"
    if os.path.exists(g) and load(f) and load(g):
        fam,sc=k.rsplit("-",1); rows.setdefault(sc,[]).append((fam,load(f),load(g)))
for sc,rs in rows.items():
    print(f"{sc:20s}"+"".join(f"{h:>28s}" for h in ("mean KB","end KB","quiet KB","CPU s","written KB","peak RSS MB")))
    lg=[0]*6
    for fam,(x,_),(y,fm) in rs:
        print(f"{fam:20s}"+"".join(f"{p:11.0f} >{q:9.0f} {q/p:5.2f}" for p,q in zip(x,y)),fm)
        lg=[l+math.log(q/p) for l,p,q in zip(lg,x,y)]
    print(f"{'geometric mean':20s}"+"".join(f"{math.exp(l/len(rs)):28.3f}" for l in lg))
