import resource, subprocess, sys, time, json
t=time.time(); p=subprocess.run(sys.argv[2:], stdout=subprocess.PIPE, stderr=subprocess.PIPE)
w=time.time()-t; r=resource.getrusage(resource.RUSAGE_CHILDREN)
print(json.dumps({"label":sys.argv[1],"rc":p.returncode,"wall":round(w,3),"cpu":round(r.ru_utime+r.ru_stime,3),"maxrss_mb":round(r.ru_maxrss/1024,1),"err":p.stderr.decode()[-300:]}))
sys.stdout.flush()
