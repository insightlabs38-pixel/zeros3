# sample.py PID OUT: every second, summed RSS (MiB) of PID's descendants and the drop in free space under /tmp; until PID exits
import os, sys, time, json
pid=int(sys.argv[1]); peak=0; st=os.statvfs('/tmp'); free0=st.f_bavail*st.f_frsize; dpeak=0; t0=time.time()
def kids():
    par={}
    for p in os.listdir('/proc'):
        if p.isdigit():
            try:
                s=open(f'/proc/{p}/stat').read(); f=s[s.rindex(')')+2:].split()
                par[int(p)]=(int(f[1]),int(f[21]))
            except Exception: pass
    tree={pid}; changed=True
    while changed:
        changed=False
        for p,(pp,_) in par.items():
            if pp in tree and p not in tree: tree.add(p); changed=True
    return sum(par[p][1] for p in tree if p in par)*4096
while os.path.exists(f'/proc/{pid}'):
    try:
        if open(f'/proc/{pid}/stat').read().split(') ')[1][0]=='Z': break
    except Exception: break
    peak=max(peak,kids()); st=os.statvfs('/tmp'); dpeak=max(dpeak,free0-st.f_bavail*st.f_frsize); time.sleep(1)
json.dump({'peak_tree_rss_mib':peak>>20,'peak_scratch_mib':dpeak>>20,'seconds':round(time.time()-t0,1)},open(sys.argv[2],'w'))
