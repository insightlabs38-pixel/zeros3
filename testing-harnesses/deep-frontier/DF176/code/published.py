#!/usr/bin/env python3
"""Published images with their originals. published.py NEW PIN WORK SET FILE... > rows.jsonl"""
import json, os, resource, shutil, subprocess, sys, time, hashlib
new, pin, work, name, files = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), os.path.abspath(sys.argv[3]), sys.argv[4], [os.path.abspath(f) for f in sys.argv[5:]]
def sha(p):
    h = hashlib.sha256()
    with open(p, "rb") as f:
        while b := f.read(1 << 20): h.update(b)
    return h.hexdigest()
def run(*a):
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time(); p = subprocess.run(a, check=True, capture_output=True, text=True); r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return p.stdout, dict(wall=round(time.time() - t, 2), cpu=round(r1.ru_utime + r1.ru_stime - r0.ru_utime - r0.ru_stime, 2))
def du(d): return round(int(subprocess.check_output(["du", "-s", "-B1", d]).split()[0]) / 1e6, 1)
def row(**k): print(json.dumps(dict(set=name, **k)), flush=True)
shutil.rmtree(work, ignore_errors=True); os.makedirs(work); raws = []
for i, f in enumerate(files):
    raws.append(f"{work}/{i}.raw"); subprocess.run(["qemu-img", "convert", "-O", "raw", f, raws[i]], check=True)
    row(op="input", file=os.path.basename(f), mb=round(os.path.getsize(f) / 1e6, 1), allocated_mb=du(raws[i]))
for arm in ("image", "pin", "pin-state", "pin-file"):
    d, bin, vol = f"{work}/{arm}", new if arm == "image" else pin, None; caps = []
    for i, f in enumerate(files):
        if arm == "image":
            out, m = run(bin, "image", "capture", "-store", d, "-original", *(["-volume", vol] if vol else []), f); r = json.loads(out); vol = r["volume"]; o = r["originals"][0]; caps.append((r["states"][0]["generation"], o["volume"]))
            row(arm=arm, op="capture", i=i, clusters=o["note"].get("clusters", 0), original_data_mb=round(o["data_bytes"] / 1e6, 2), cloned_mb=round(o["cloned_bytes"] / 1e6, 1), store_mb=du(d), **m)
        else:
            todo = {"pin": [raws[i], f], "pin-state": [raws[i]], "pin-file": [f]}[arm]; w = c = 0
            for x in todo: _, m = run(bin, "volume", "import", "-store", d, x); w += m["wall"]; c += m["cpu"]
            row(arm=arm, op="capture", i=i, store_mb=du(d), wall=round(w, 2), cpu=round(c, 2))
    if arm == "image":
        for i, f in enumerate(files):
            out = work + "/out"
            _, m = run(bin, "image", "restore", "-store", d, "-original", "-out", out, caps[i][1]); assert sha(out) == sha(f); os.remove(out); row(arm=arm, op="restore-original", i=i, exact=True, **m)
            _, m = run(bin, "image", "restore", "-store", d, "-gen", str(caps[i][0]), "-out", out, vol); assert sha(out) == sha(raws[i]); os.remove(out); row(arm=arm, op="restore-raw", i=i, exact=True, **m)
ps = [(arm, subprocess.Popen([new if arm == "image" else pin, "repack", "-store", f"{work}/{arm}", "-apply"], stdout=subprocess.DEVNULL)) for arm in ("image", "pin", "pin-state", "pin-file")]
for arm, p in ps: assert p.wait() == 0; row(arm=arm, op="settled", store_mb=du(f"{work}/{arm}"))
subprocess.run([new, "verify", "-store", f"{work}/image", "-deep"], check=True, stdout=subprocess.DEVNULL); row(arm="image", op="verify-deep", ok=True)
shutil.rmtree(work)
