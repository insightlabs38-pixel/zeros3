import subprocess, json, numpy as np, zarr, tensorstore as ts, hashlib, sys
Z="/tmp/zeros3"
def run(*a): return subprocess.run([Z,*a],capture_output=True,check=True,text=True).stdout
t=json.loads(run("array","import","-store","s1","/home/user/zeros3/testdata/df217/zarr"))["tree"]
np.save("w.npy", np.full((2,2,1),7.0))
run("array","write","-store","s1","-box","0:2,0:2,0:1","-npy",t,"grp/t","w.npy")
run("tree","bundle-export","-store","s1","-out","t.bundle",t)
run("tree","bundle-import","-store","s2","t.bundle")
run("tree","export","-store","s2","-out","dir",t)
chk={a["path"]:a["elements_sha256"] for a in json.loads(run("array","check","-store","s2","-digest",t))["arrays"]}
bad=0
for p,d in chk.items():
    a=zarr.open_array(f"dir/{p}",mode="r")[...]
    ok = hashlib.sha256(np.ascontiguousarray(a).astype(a.dtype.newbyteorder("<")).tobytes()).hexdigest()==d
    try:
        b=ts.open({"driver":"zarr3","kvstore":{"driver":"file","path":f"dir/{p}/"}}).result().read().result()
        ok = ok and np.asarray(b).tobytes()==np.ascontiguousarray(a).tobytes()
    except Exception as e: print(p,"tensorstore:",str(e)[:80])
    bad+=not ok; print(p,ok)
print("bad",bad)
