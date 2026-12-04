import json,sys
rows={}
for l in open(sys.argv[1]):
    r=json.loads(l); L=r["label"]; d=rows.setdefault(L,{})
    if r.get("kind")=="F18_READ":
        d["rd_obj"]=d.get("rd_obj",0)+r["objects"]; d["rd_bad"]=d.get("rd_bad",0)+r["mismatch"]+r["read_errors"]; d["rd_wall"]=round(d.get("rd_wall",0)+r["wall_s"],3); continue
    p=r["phase"]
    if p=="start": d["start"]=r["alloc_auth"]
    if p=="authority:optimize":
        d["cpu"]=r["cpu_s"]; d["wall"]=r["wall_s"]; d["rss"]=r["maxrss_kb"]//1024
        rep=r.get("report",{}); d["planned"]=rep.get("planned_bytes"); d["enc"]=rep.get("encodes"); d["chg"]=len(rep.get("changes") or [])
    if p=="verify":
        if "final" in d: d["coldfinal"]=r["alloc_auth"]; d["cverify"]=r["rc"]
        else: d["final"]=r["alloc_auth"]; d["verify"]=r["rc"]
    if p=="tier:rebalance": d["rebcpu"]=round(r["cpu_s"],2)
    if p=="readtest": d["read"]=r["rc"]; d["rtail"]=r.get("tail",[""])[-1][:60]
for L,d in rows.items():
    print(L, " ".join(f"{k}={v}" for k,v in d.items()))
