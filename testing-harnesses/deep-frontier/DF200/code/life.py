# Builds the stores of the hold-out: pin with all cold, pin and new with default rules (new: ("new","history") on the final engine).
import subprocess,os,concurrent.futures as cf
os.chdir('/tmp/lab'); os.makedirs('B',exist_ok=True)
def run(x):
    a,d,k,p=x; n=f"{a}-{d}-{k}-{p}"
    e=dict(os.environ,LAB_ARM=a,LAB_SAVE=f"/tmp/lab/stores/{n}",LAB_DATA=f"/tmp/lab/{d}",LAB_KIND=k,LAB_POLICY=p)
    return n,subprocess.run([f"./{a}.bin","-test.run","^TestDF200Lab$","-test.timeout","30m"],env=e,stdout=open(f"B/{n}.txt","w"),stderr=subprocess.STDOUT).returncode
jobs=[(a,d,k,p) for d in ("sympy","botocore","pandas") for k in ("tree","volume") for a,p in (("pin","cold"),("pin","default"),("new","default"))]
with cf.ThreadPoolExecutor(3) as e:
    for r in e.map(run,jobs): print(r,flush=True)
