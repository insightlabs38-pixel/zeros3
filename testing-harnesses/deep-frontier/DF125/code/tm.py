import resource,subprocess,sys,time
t=time.time(); r=subprocess.run(sys.argv[2:]); d=time.time()-t; u=resource.getrusage(resource.RUSAGE_CHILDREN)
open(sys.argv[1],"w").write("[%.2f,%.2f,%d]"%(d,u.ru_utime+u.ru_stime,u.ru_maxrss)); sys.exit(r.returncode)
