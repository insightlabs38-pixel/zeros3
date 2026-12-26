# reads.py OUT ROUNDS NETS SRC: both engines (and the pin twice) read copies of the stores of life.py, one after the other.
import subprocess,os,sys
os.chdir('/tmp/lab')
out=sys.argv[1]; rounds=int(sys.argv[2]); nets=sys.argv[3].split(','); src=sys.argv[4]
f=open(out,'a')
for r in range(1,rounds+1):
    for net in nets:
        for d in ("sympy","botocore","pandas"):
            for k in ("tree","volume"):
                arms=[("pin","pin"),("new","new"),("pin2","pin")]
                if r%2==0: arms.reverse()
                for a,b in arms:
                    e=dict(os.environ,LAB_ARM=a,LAB_LOAD=f"/tmp/lab/stores/pin-{d}-{k}-{src}",LAB_DATA=f"/tmp/lab/{d}",LAB_KIND=k,LAB_POLICY=src,LAB_NET=net,LAB_ROUND=str(r))
                    p=subprocess.run([f"./{b}.bin","-test.run","^TestDF200Lab$","-test.timeout","20m"],env=e,capture_output=True,text=True)
                    if p.returncode: print(a,d,k,net,p.stdout[-800:],p.stderr[-300:],flush=True)
                    for l in p.stdout.splitlines():
                        if l.startswith('{'): f.write(l+"\n")
                    f.flush()
print("done")
