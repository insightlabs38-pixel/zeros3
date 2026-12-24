"""A/B of GETs by curl: usage get.py PORT ROUNDS CLIENTS RANGE|- PATH... ; prints MB/s and server CPU ms per GB, medians"""
import subprocess,sys,time,statistics as st,random
port,rounds,cl,rng=sys.argv[1],int(sys.argv[2]),int(sys.argv[3]),sys.argv[4]; paths=sys.argv[5:]
pid=open(f"/home/user/lab/pid.{port}").read().strip()
cpu=lambda: sum(map(int,open(f"/proc/{pid}/stat").read().rsplit(")",1)[1].split()[11:13]))*10
base=["curl","-s","-o","/dev/null","-w","%{size_download} %{time_total}\n","--aws-sigv4","aws:amz:us-east-1:s3","-u","AKIAZEROS3EXAMPLE01:zeros3exampleSecretKeyForM1TestingOnly01","-H","x-amz-content-sha256: UNSIGNED-PAYLOAD"]
if rng!="-": base+=["-r",rng]
res={p:[] for p in paths}
for r in range(rounds):
    for p in random.sample(paths,len(paths)):
        c=cpu(); t=time.time(); ps=[subprocess.Popen(base+[f"http://127.0.0.1:{port}{p}"],stdout=subprocess.PIPE,text=True) for _ in range(cl)]
        n=sum(int(x.communicate()[0].split()[0]) for x in ps); t=time.time()-t; res[p].append((n/1e6/t,(cpu()-c)/(n/1e9),n))
for p in paths: v=res[p][1:] or res[p]; print(f"{st.median(x[0] for x in v):8.0f} MB/s {st.median(x[1] for x in v):7.0f} CPU-ms/GB {v[0][2]/1e6:8.1f} MB  {p}")
