# rd.py BIN STORE [reps]: per-object whole GET latency (local test server, throwaway credentials), cold then warm
import sys,subprocess,time,os,signal,http.client
import boto3
from botocore.client import Config
b,store=sys.argv[1:3]; reps=int(sys.argv[3]) if len(sys.argv)>3 else 3
port=19877; pre=os.environ.get("PRE","rel/")
p=subprocess.Popen([b,"serve","-store",store,"-addr",f"127.0.0.1:{port}","-access-key","panel","-secret-key","panelpanel"]+os.environ.get("RDARGS","").split(),stdout=open("/dev/null","w"),stderr=open(os.path.dirname(store)+"/rd.log","w"))
c=boto3.client("s3",endpoint_url=f"http://127.0.0.1:{port}",aws_access_key_id="panel",aws_secret_access_key="panelpanel",region_name="us-east-1",config=Config(signature_version="s3v4",proxies={}))
for _ in range(100):
    try: bk=c.list_buckets()["Buckets"][0]["Name"]; break
    except Exception: time.sleep(.1)
objs=[(o["Key"],o["Size"]) for pg in c.get_paginator("list_objects_v2").paginate(Bucket=bk,Prefix=pre) for o in pg.get("Contents",[])]
def get(k,reps):
    u=c.generate_presigned_url("get_object",Params={"Bucket":bk,"Key":k}); a=[]
    for _ in range(reps): a+=["-o","/dev/null",u]
    o=subprocess.run(["curl","-s","--noproxy","*","-w","%{time_total} %{http_code} %{size_download}\n"]+a,capture_output=True,text=True).stdout.split("\n")
    return [(float(x.split()[0])*1e3,int(x.split()[1]),int(x.split()[2])) for x in o if x]
rows=[]
for k,n in objs:
    subprocess.run("sync; echo 3 > /proc/sys/vm/drop_caches",shell=True); ts=[]
    for t,s,m in get(k,1+reps):
        assert s==200 and m==n; ts.append(t)
    rows.append((ts[0],min(ts[1:]),n,k))
rows.sort(reverse=True); print("cold_ms warm_ms MB MB/s_warm key")
cs=sorted(r[0] for r in rows); print("cold p50 %.1f p90 %.1f max %.1f"%(cs[len(cs)//2],cs[len(cs)*9//10],cs[-1]))
for a,w,n,k in rows[:int(os.environ.get("N","22"))]: print(f"{a:7.1f} {w:7.1f} {n/1e6:6.2f} {n/1e3/w:7.0f} {k}")
print("sum cold %.0f warm %.0f MB %.0f n %d"%(sum(r[0] for r in rows),sum(r[1] for r in rows),sum(r[2] for r in rows)/1e6,len(rows)))
p.send_signal(signal.SIGTERM); p.wait()
