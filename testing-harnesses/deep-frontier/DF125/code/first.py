# first.py RD BIN STORE N: N fresh servers, each reads a few objects once; wall and server CPU (ms)
import sys; src=open(sys.argv.pop(1)).read().split("rows=[]")[0]; N=int(sys.argv.pop(3)); argv=list(sys.argv)
import signal,os
ks=os.environ.get("KS","rel/grep/00,rel/grep/02,rel/grep/03,rel/typescript/03").split(",")
res={k:[] for k in ks}
def cpu(p): f=open(f"/proc/{p}/schedstat").read(); return sum(int(open(f"/proc/{p}/task/{t}/schedstat").read().split()[0]) for t in os.listdir(f"/proc/{p}/task"))/1e6
for i in range(N):
    sys.argv=list(argv); g={}; exec(src,g); pid=g["p"].pid
    for k in ks: a=cpu(pid); w=g["get"](k,1)[0][0]; res[k].append((w,cpu(pid)-a))
    g["p"].send_signal(signal.SIGTERM); g["p"].wait()
for k in ks: a=sorted(res[k]); print("%-20s min %.1f med %.1f cpu %.1f"%(k,a[0][0],a[len(a)//2][0],sorted(x[1] for x in a)[len(a)//2]),end=" | ")
print()
