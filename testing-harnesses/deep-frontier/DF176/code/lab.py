#!/usr/bin/env python3
"""Captures a history of history.py state by state into a running server, in several ways, and restores from it.
  lab.py NEW_ENGINE PIN_ENGINE HISTORY_DIR WORK_DIR ROUNDS > rows.jsonl
Arms: image (this change: `image capture -chain` of each new overlay), nbd (pin: qemu-img convert of the whole disk into one
volume through `zeros3 nbd`), sync-raw (pin: the guest's view as an object, chunks negotiated), sync-qcow2 (pin: the
overlay file itself as an object; its states exist only after qemu has read the whole chain again).
Every state is compared with stateN.raw. Loopback bytes count both directions once."""
import glob, hashlib, json, os, re, resource, shutil, signal, subprocess, sys, time
new, pin, hist, work, rounds = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), os.path.abspath(sys.argv[3]), os.path.abspath(sys.argv[4]), int(sys.argv[5])
os.environ.update(AWS_ACCESS_KEY_ID="LABKEY", AWS_SECRET_ACCESS_KEY="labsecret", AWS_REGION="us-east-1"); os.environ.pop("AWS_SESSION_TOKEN", None)
N = len(glob.glob(hist + "/layer*.qcow2")); T = os.sysconf("SC_CLK_TCK"); port = 9170
def lo(): return int(re.search(r"lo:\s*(\d+)", open("/proc/net/dev").read())[1])
def cpu(p): f = open(f"/proc/{p.pid}/stat").read().rsplit(")", 1)[1].split(); return (int(f[11]) + int(f[12])) / T
def io(p): return int(re.search(r"^write_bytes: (\d+)", open(f"/proc/{p.pid}/io").read(), re.M)[1])
def hwm(p): return int(re.search(r"VmHWM:\s+(\d+)", open(f"/proc/{p.pid}/status").read())[1]) / 1024
def sha(path):
    h = hashlib.sha256()
    with open(path, "rb") as f:
        while b := f.read(1 << 20): h.update(b)
    return h.hexdigest()
truth = [sha(f"{hist}/state{i+1}.raw") for i in range(N)]
def du(d): return int(subprocess.check_output(["du", "-s", "-B1", d]).split()[0])
class Server:
    def __init__(s, bin, d):
        global port; port += 1; s.dir = d; s.url = f"http://127.0.0.1:{port}"; s.bin = bin; s.log = open(d + ".log", "w")
        s.p = subprocess.Popen([bin, "serve", "-store", d, "-addr", f"127.0.0.1:{port}"], stdout=s.log, stderr=s.log)
        for _ in range(200):
            if subprocess.run(["curl", "-s", "-o", "/dev/null", s.url]).returncode == 0: return
            time.sleep(.05)
        raise SystemExit("no server")
    def stop(s): s.p.send_signal(signal.SIGINT); s.p.wait()
def measure(s, fn):
    c0, l0, w0 = cpu(s.p), lo(), io(s.p); r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time()
    v = fn(); t = time.time() - t; r1 = resource.getrusage(resource.RUSAGE_CHILDREN)
    return v, dict(wall=round(t, 3), client_cpu=round(r1.ru_utime + r1.ru_stime - r0.ru_utime - r0.ru_stime, 3), server_cpu=round(cpu(s.p) - c0, 3), wire_mb=round((lo() - l0) / 1e6, 2), server_write_mb=round((io(s.p) - w0) / 1e6, 2))
def sh(*a): return subprocess.run(a, check=True, capture_output=True, text=True).stdout
def row(**k): print(json.dumps(k), flush=True)
def nbd(s, vol, write, fn):
    sock = work + "/nbd.sock"
    if os.path.exists(sock): os.remove(sock)
    p = subprocess.Popen([s.bin, "nbd", "-endpoint", s.url, "-listen", sock] + (["-write"] if write else []) + [vol], stderr=subprocess.DEVNULL, stdout=subprocess.DEVNULL)
    while not os.path.exists(sock): time.sleep(.01)
    try: return fn(f"nbd+unix:///{{}}?socket={sock}")
    finally: p.send_signal(signal.SIGINT); p.wait()
def arm(name, rnd):
    d = f"{work}/{name}"; shutil.rmtree(d, ignore_errors=True); bin = new if name.startswith("image") else pin
    s = Server(bin, d); vol, gens = None, []; size = os.path.getsize(f"{hist}/state1.raw")
    if name.startswith("sync"): sh("curl", "-sf", "-H", "x-amz-content-sha256: UNSIGNED-PAYLOAD", "-X", "PUT", "--aws-sigv4", "aws:amz:us-east-1:s3", "-u", "LABKEY:labsecret", s.url + "/b")
    if name == "nbd": vol = json.loads(sh(bin, "volume", "create", "-endpoint", s.url, "-size", str(size)))["volume"]
    for i in range(1, N + 1):
        layer = f"{hist}/layer{i}.qcow2"
        def step():
            if name == "image": return sh(bin, "image", "capture", "-endpoint", s.url, "-chain", *(["-volume", vol] if vol else []), layer)
            if name == "nbd": return nbd(s, vol, True, lambda u: sh("qemu-img", "convert", "-n", "-f", "qcow2", "-O", "raw", layer, u.format(vol)))
            if name == "sync-raw":
                sh("qemu-img", "convert", "-f", "qcow2", "-O", "raw", layer, work + "/x.raw")
                return sh(bin, "sync", "-endpoint", s.url, work + "/x.raw", "s3://b/disk.raw")
            return sh(bin, "sync", "-endpoint", s.url, layer, f"s3://b/layer{i}.qcow2")
        v, m = measure(s, step)
        if name == "image": v = json.loads(v); vol = v["volume"]; gens.append(v["states"][-1]["generation"]); m["changed_mb"] = round(sum(x["changed_bytes"] for x in v["states"]) / 1e6, 2)
        if name == "nbd": gens.append(json.loads(sh(bin, "volume", "generations", "-endpoint", s.url, vol))["generations"][-1])
        row(history=os.path.basename(hist), round=rnd, arm=name, op="capture", state=i, **m)
    row(history=os.path.basename(hist), round=rnd, arm=name, op="server", rss_mb=round(hwm(s.p)), store_mb=round(du(d) / 1e6, 1))
    # Restores of the newest state, and of its changes to a host that has the state before.
    out = work + "/out"
    def clean():
        for f in glob.glob(out + "*") + [work + "/x.raw"]:
            if os.path.exists(f): os.remove(f)
    if name in ("image", "nbd"):
        for i in range(N):  # exactness of all
            clean(); sh(bin, "volume", "export", "-endpoint", s.url, "-gen", str(gens[i]), "-out", out, vol); assert sha(out) == truth[i], (name, i)
    clean()
    def restore():
        if name == "image": sh(bin, "image", "restore", "-endpoint", s.url, "-out", out, vol)
        elif name == "nbd": nbd(s, vol, False, lambda u: sh("qemu-img", "convert", "-f", "raw", "-O", "raw", u.format(vol + "@head"), out))
        elif name == "sync-raw": sh("curl", "-sf", "-H", "x-amz-content-sha256: UNSIGNED-PAYLOAD", "--aws-sigv4", "aws:amz:us-east-1:s3", "-u", "LABKEY:labsecret", "-o", out, s.url + "/b/disk.raw")
        else:
            for i in range(1, N + 1): sh("curl", "-sf", "-H", "x-amz-content-sha256: UNSIGNED-PAYLOAD", "--aws-sigv4", "aws:amz:us-east-1:s3", "-u", "LABKEY:labsecret", "-o", f"{work}/layer{i}.qcow2", s.url + f"/b/layer{i}.qcow2")
            sh("qemu-img", "convert", "-f", "qcow2", "-O", "raw", f"{work}/layer{N}.qcow2", out)
    _, m = measure(s, restore); assert sha(out) == truth[-1], name; row(history=os.path.basename(hist), round=rnd, arm=name, op="restore", **m)
    if name == "image":
        for trust in ([], ["-trust-backing"]):
            clean(); base = f"{hist}/state{N-1}.raw"
            _, m = measure(s, lambda: sh(bin, "image", "restore", "-endpoint", s.url, "-format", "qcow2", "-base", str(gens[-2]), "-backing", base, *trust, "-out", out, vol))
            sh("qemu-img", "check", out); sh("qemu-img", "compare", "-f", "qcow2", "-F", "raw", out, f"{hist}/state{N}.raw")
            row(history=os.path.basename(hist), round=rnd, arm=name, op="restore-delta" + ("-trusted" if trust else ""), file_mb=round(du(out) / 1e6, 2), **m)
    clean(); s.stop()
    if rnd == 0:
        sh(bin, "repack", "-store", d, "-apply"); row(history=os.path.basename(hist), round=rnd, arm=name, op="settled", store_mb=round(du(d) / 1e6, 1))
    shutil.rmtree(d, ignore_errors=True); os.remove(d + ".log")
os.makedirs(work, exist_ok=True)
arms = ["image", "nbd", "sync-raw", "sync-qcow2"]
for r in range(rounds):
    for a in arms[r % 4:] + arms[:r % 4]: arm(a, r)
