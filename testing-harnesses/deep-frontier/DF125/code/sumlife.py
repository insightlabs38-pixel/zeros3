import json,sys,collections
rows=[json.loads(l) for l in open(sys.argv[1])]
runs=[];
for r in rows:
    if r.get("epoch")==0: runs.append([])
    runs[-1].append(r)
M=1e6
print("arm            log  total auth  plan | ing_s icpu maint_s mcpu  mwr rdGB | pk_in pk_mt hwm | cold r4k50/99 rel50/99 sm50/99 rcpu MB | warm r4k rel sm list")
for R in runs:
    E=[r for r in R if "epoch" in r]; l=E[-1]
    s=lambda k:sum(r.get(k,0) for r in E)
    a=l["alloc"]; pc=a.get("plan-cache",0)
    g=lambda k:l.get(k,0)
    print(f'{l["arm"]:12} {l["logical"]/M:6.1f} {a["total"]/M:6.1f} {(a["total"]-pc)/M:6.1f} {pc/M:5.1f}| {s("ingest_s"):5.1f} {s("ingest_cpu"):5.1f} {s("maint_s"):6.1f} {s("maint_cpu"):6.1f} {s("maint_wr")/M:6.0f} {s("maint_rchar")/1e9:5.1f}| {max(r.get("peak_ingest",0) for r in E)/M:5.0f} {max(r.get("peak_maint",0) for r in E)/M:5.0f} {max(r["hwm"] for r in E)/M:5.0f}| {g("cold_r4k_p50"):.2f}/{g("cold_r4k_p99"):.1f} {g("cold_rel_p50"):.1f}/{g("cold_rel_p99"):.1f} {g("cold_small_p50"):.2f}/{g("cold_small_p99"):.1f} {g("cold_read_cpu"):.1f} {g("cold_read_bytes")/M:.0f}| {g("warm_r4k_p50"):.2f}/{g("warm_r4k_p99"):.1f} {g("warm_rel_p50"):.1f}/{g("warm_rel_p99"):.1f} {g("warm_small_p50"):.2f}/{g("warm_small_p99"):.1f} {g("warm_list_s")*1e3:.0f}ms rcpu {g("warm_read_cpu"):.1f} epochs {len(E)}')
    if len(sys.argv)>2:
        for r in E: print("   e%d in %.1f log %.1f alloc_in %.1f alloc %.1f pc %.1f | ing %.2fs cpu %.1f put %.1f/%.1f | maint %.1fs cpu %.1f wr %.0f passes %s hwm %.0f %s"%(r["epoch"],r["in"]/M,r["logical"]/M,r["alloc_ingest"]["total"]/M,r["alloc"]["total"]/M,r["alloc"].get("plan-cache",0)/M,r["ingest_s"],r["ingest_cpu"],r["put_p50"],r["put_p99"],r.get("maint_s",0),r.get("maint_cpu",0),r.get("maint_wr",0)/M,r.get("maint_passes"),r["hwm"]/M,{k:round(v/M,1) for k,v in r["alloc"].items() if v>3e5 and k!="total"}))
