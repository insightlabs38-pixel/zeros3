#!/bin/bash
# Offline CLI A/B: gc -apply, then default repack -apply, per store, interleaved base/cand.
S=${S:?}; out=$1
for r in 1 2; do for st in srcraw versraw randraw mixedraw bigraw; do for b in base cand; do
 d=$S/work/cli; rm -rf $d; cp -a $S/st/$st $d; sync; echo 3 > /proc/sys/vm/drop_caches
 $S/bin/zeros3-$b gc -store $d -apply -json > /dev/null 2>&1
 python3 - "$S/bin/zeros3-$b" "$d" "$st" "$b" "$r" <<'PY' >> $out
import json,subprocess,sys,time,resource,os
binp,d,st,b,r=sys.argv[1:]
t=time.time(); p=subprocess.run([binp,'repack','-store',d,'-apply','-json'],capture_output=True); w=time.time()-t
ru=resource.getrusage(resource.RUSAGE_CHILDREN)
j=json.loads(p.stdout)
du=sum(os.path.getsize(os.path.join(a,f)) for a,_,fs in os.walk(d) for f in fs)
v=subprocess.run([binp,'verify','-store',d],capture_output=True).returncode
print(json.dumps(dict(round=int(r),store=st,bin=b,bytes_after=du,verify=v,wall_s=round(w,3),cpu_s=round(ru.ru_utime+ru.ru_stime,3),maxrss_kb=ru.ru_maxrss,
 selected=j.get('packs_selected'),rewritten=j.get('packs_rewritten'),raw_cand=j.get('raw_candidate_packs',0),raw_sel=j.get('raw_selected_packs',0),probe=j.get('benefit_probe_bytes',0))))
PY
done; done; done
