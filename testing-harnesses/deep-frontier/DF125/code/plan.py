import subprocess,json,sys,resource,time,os
S,store,binary=sys.argv[1:4]
print("%-28s %6s %6s %5s | %8s %8s %8s %7s %5s %6s | %s"%("variant","wall","cpu","rss","objMB","bytesMB","compMB","encodes","opts","search","deltas/loc/pins/cdc"))
for v in sys.argv[4:]:
    t=time.time(); a=resource.getrusage(resource.RUSAGE_CHILDREN)
    r=subprocess.run(["/usr/bin/env",binary,"authority","optimize","-store",store,"-max-memory-mib","0"]+v.split(),capture_output=True,text=True,env=dict(os.environ,ZEROS3_PLAN_CACHE="off"))
    b=resource.getrusage(resource.RUSAGE_CHILDREN); w=time.time()-t
    if r.returncode: print(v,r.stderr[-300:]); continue
    j=json.loads(r.stdout); p=j["planned"]
    open(S+"/out/plan-last.json","w").write(r.stdout)
    print("%-28s %6.1f %6.1f %5.0f | %8.2f %8.2f %8.2f %7d %5d %6.1f | %s/%s/%s/%s depth %s 4k %.0f whole %.0f"%(v or "default",w,b.ru_utime+b.ru_stime-a.ru_utime-a.ru_stime,b.ru_maxrss/1e3,p["objective"]/1e6,p["bytes"]/1e6,p["component_bytes"]/1e6,j.get("encodes",0),j.get("options",0),j.get("search_seconds",0),p.get("deltas"),p.get("local_deltas"),p.get("pins"),p.get("cdc"),p.get("max_depth"),p.get("mean_4k_us",0) or 0,p.get("mean_whole_us",0) or 0),flush=True)
