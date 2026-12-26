#!/usr/bin/env python3
"""lab.py WORK ROUNDS NAME:STATE1,STATE2,...   Each history becomes one volume on a server (loopback). A consumer has state k as a raw file
and wants state k+1. Arms, in rotated order, each on a copy of its own that is read into the page cache first:
  checkout   zeros3 volume checkout                      (NEW)
  fallback   the same with -check: the file is read      (NEW)
  export     zeros3 volume export, a new file            (PIN)
  delta      zeros3 image restore -format qcow2 -base, the backing file compared first   (PIN)
  trust      the same with -trust-backing                (PIN)
  nbdcopy    nbdcopy of the whole export, a new file     (PIN)
  bitmap     nbd_incremental.py by qemu:dirty-bitmap     (NEW)
Every result is compared with the state. Prints one JSON line per run. ZNEW, ZPIN: the binaries."""
import filecmp, json, os, resource, shutil, subprocess, sys, time
work, rounds = os.path.abspath(sys.argv[1]), int(sys.argv[2])
new, pin, here = os.environ["ZNEW"], os.environ["ZPIN"], os.path.dirname(os.path.abspath(__file__))
def serve(z, store, port, sock, *more):
    p = subprocess.Popen([z, "serve", "-store", store, "-addr", f"127.0.0.1:{port}", "-nbd", sock, *more], stderr=open(sock + ".log", "w"))
    for _ in range(200):
        if os.path.exists(sock) or p.poll() is not None: break
        time.sleep(.05)
    if p.poll() is None and os.path.exists(sock): return p
    p.kill(); sys.exit("no server: " + open(sock + ".log").read())
def cpu(pid): f = open(f"/proc/{pid}/stat").read().rsplit(")", 1)[1].split(); return (int(f[11]) + int(f[12])) / 100
def sent(pid): return int([l for l in open(f"/proc/{pid}/io") if l.startswith("wchar")][0].split()[1])
def blocks(p): return os.stat(p).st_blocks * 512 if os.path.exists(p) else 0
def same(a, b): return subprocess.run(["cmp", "-s", a, b]).returncode == 0
def out(*a): return subprocess.run(a, check=True, capture_output=True, text=True).stdout
os.makedirs(work, exist_ok=True)
port = int(os.environ.get("PORT", 9410))
for arg in sys.argv[3:]:
    name, states = arg.split(":"); states = states.split(",")
    store = f"{work}/{name}.store"
    if not os.path.exists(store):
        vol = json.loads(out(pin, "volume", "import", "-store", store, states[0]))["volume"]
        a = states[0]
        for b in states[1:]: # changed 4 KiB blocks, in long runs as a guest writes them
            A, B = open(a, "rb"), open(b, "rb"); off = 0; runs = []
            while True:
                x, y = A.read(1 << 20), B.read(1 << 20)
                if not y: break
                if x != y:
                    for o in range(0, len(y), 4096):
                        if x[o:o+4096] != y[o:o+4096]:
                            if runs and runs[-1][0] + runs[-1][1] == off + o: runs[-1][1] += 4096
                            else: runs.append([off + o, 4096])
                off += len(y)
            sock = f"{work}/w.sock"
            if os.path.exists(sock): os.remove(sock)
            p = serve(pin, store, port, sock, "-nbd-write")
            subprocess.run(["/usr/bin/python3.12", "-c", "import nbd,json,sys,os\nh=nbd.NBD();h.set_export_name(sys.argv[2]);h.connect_unix(sys.argv[1]);f=os.open(sys.argv[3],0)\nz=bytes(1<<20)\nfor o,l in json.load(sys.stdin):\n  while l:\n    k=min(l,1<<20);b=os.pread(f,k,o)\n    h.pwrite(b,o) if b!=z[:k] else h.trim(k,o)\n    o+=k;l-=k\nh.flush();h.shutdown()", sock, vol, b], input=json.dumps(runs), text=True, check=True)
            p.terminate(); p.wait(); a = b
    vol = json.loads(out(pin, "volume", "list", "-store", store))[0]["volume"]
    gens = json.loads(out(pin, "volume", "generations", "-store", store, vol)); assert len(gens) == len(states), gens
    env = f"{work}/{name}"; os.makedirs(env, exist_ok=True)
    servers = {z: serve(z, s, port + i, f"{env}/{i}.sock") for i, (z, s) in enumerate([(new, store), (pin, store + ".pin")])
               if s == store or os.path.exists(s) or not subprocess.run(["cp", "-a", store, s]).returncode}
    url = {new: f"http://127.0.0.1:{port}", pin: f"http://127.0.0.1:{port+1}"}
    arms = os.environ.get("ARMS", "checkout,fallback,export,delta,trust,nbdcopy,bitmap").split(",")
    try:
        for r in range(rounds):
            for k in range(1, len(states)):
                for arm in arms[(r + k) % len(arms):] + arms[:(r + k) % len(arms)]:
                    d = f"{env}/disk.raw"; o = f"{env}/out"; rc = f"{env}/.disk.raw.zeros3"
                    for f in (d, o, rc, rc + "-new"):
                        if os.path.exists(f): os.remove(f)
                    z = new if arm in ("checkout", "fallback", "bitmap") else pin
                    if arm in ("checkout", "fallback"): out(new, "volume", "checkout", "-endpoint", url[new], "-gen", str(gens[k-1]), "-out", d, vol)
                    elif arm in ("delta", "trust", "bitmap"): shutil.copyfile(states[k-1], d); subprocess.run(["fallocate", "-d", d])
                    os.sync(); subprocess.run(["cmp", "-s", d, "/dev/null"])
                    cmd = {
                        "checkout": [new, "volume", "checkout", "-endpoint", url[new], "-gen", str(gens[k]), "-out", d, vol],
                        "fallback": [new, "volume", "checkout", "-check", "-endpoint", url[new], "-gen", str(gens[k]), "-out", d, vol],
                        "export": [pin, "volume", "export", "-endpoint", url[pin], "-gen", str(gens[k]), "-out", o, vol],
                        "delta": [pin, "image", "restore", "-endpoint", url[pin], "-format", "qcow2", "-gen", str(gens[k]), "-base", str(gens[k-1]), "-backing", d, "-out", o, vol],
                        "trust": [pin, "image", "restore", "-endpoint", url[pin], "-format", "qcow2", "-gen", str(gens[k]), "-base", str(gens[k-1]), "-backing", d, "-trust-backing", "-out", o, vol],
                        "nbdcopy": ["nbdcopy", "--flush", f"nbd+unix:///{vol}@{gens[k]}?socket={env}/1.sock", o],
                        "bitmap": ["/usr/bin/python3.12", here + "/nbd_incremental.py", f"{env}/0.sock", f"{vol}@{gens[k]}", f"qemu:dirty-bitmap:{gens[k-1]}", d]}[arm]
                    sp = servers[z].pid; c0, s0, u0 = cpu(sp), sent(sp), resource.getrusage(resource.RUSAGE_CHILDREN)
                    b0 = blocks(d); t = time.time(); p = subprocess.run(cmd, capture_output=True, text=True); wall = time.time() - t
                    if p.returncode: sys.exit(f"{arm}: {p.stderr}")
                    u1 = resource.getrusage(resource.RUSAGE_CHILDREN)
                    row = dict(set=name, to=k+1, arm=arm, round=r, wall_ms=round(wall * 1000), server_cpu=round(cpu(sp) - c0, 2), client_cpu=round(u1.ru_utime + u1.ru_stime - u0.ru_utime - u0.ru_stime, 2),
                               sent=sent(sp) - s0, disk_written=(u1.ru_oublock - u0.ru_oublock) * 512, rss_kb=0)
                    if arm in ("checkout", "fallback"): row["res"] = {x: y for x, y in json.loads(p.stdout).items() if x.endswith("bytes") or x in ("how", "ms")}
                    if arm in ("delta", "trust"):
                        row["exact"] = subprocess.run(["qemu-img", "compare", "-q", o, states[k]]).returncode == 0
                    else: row["exact"] = same(d if arm in ("checkout", "fallback", "bitmap") else o, states[k])
                    print(json.dumps(row), flush=True)
                    if not row["exact"]: sys.exit("NOT EXACT")
    finally:
        for p in servers.values(): p.terminate(); p.wait()
    port += 2
