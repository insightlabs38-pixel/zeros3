#!/usr/bin/env python3
# ru.py LOG cmd... : run, write stdout+stderr to LOG, print wall/user/sys/maxrss
import os, subprocess, sys, time
log=sys.argv[1]; env=dict(os.environ)
for k in [k for k in env if k.startswith("AWS_")]: del env[k]
t0=time.time(); f=open(log,"w")
p=subprocess.Popen(sys.argv[2:],stdout=f,stderr=subprocess.STDOUT,env=env)
_,st,ru=os.wait4(p.pid,0)
print(f"RU wall={time.time()-t0:.2f} user={ru.ru_utime:.2f} sys={ru.ru_stime:.2f} maxrss_mib={ru.ru_maxrss/1024:.0f} status={st}")
