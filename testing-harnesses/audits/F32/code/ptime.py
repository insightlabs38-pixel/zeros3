#!/usr/bin/env python3
import resource,subprocess,sys,time
t=time.time(); rc=subprocess.call(sys.argv[1:]); r=resource.getrusage(resource.RUSAGE_CHILDREN)
print(f"F32TIME wall={time.time()-t:.2f} user={r.ru_utime:.2f} sys={r.ru_stime:.2f} maxrss_kb={r.ru_maxrss}",flush=True); sys.exit(rc)
