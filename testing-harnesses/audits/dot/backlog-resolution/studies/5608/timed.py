import json,resource,subprocess,sys,time
start=time.monotonic()
p=subprocess.run(sys.argv[2:])
r=resource.getrusage(resource.RUSAGE_CHILDREN)
open(sys.argv[1],'w').write(json.dumps(dict(exit=p.returncode,wall_s=time.monotonic()-start,maxrss_kib=r.ru_maxrss,user_s=r.ru_utime,system_s=r.ru_stime))+'\n')
raise SystemExit(p.returncode)
