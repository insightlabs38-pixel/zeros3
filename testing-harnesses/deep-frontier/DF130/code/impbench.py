#!/usr/bin/env python3
"""impbench.py: import a verified bundle, restore it to a bucket, serve with maintenance, and account for all of it.
  S=SCRATCH impbench.py bundle ZEROS3 TREE NAME          TREE -> $S/NAME.zs3b + .snap (+ .sums, sha256 of every file)
  S=SCRATCH impbench.py run NAME SECS PREP ARM=BIN ...   PREP: new (the import creates the store) | empty (an existing store) | used (one object written)
One JSON row per arm: import wall/CPU/RSS/bytes written, allocated bytes and files after import, their peak over the
run and at the end, server CPU and writes after the restore, and whether every restored object hashes to the source."""
import hashlib, hmac, datetime, http.client, json, os, re, resource, shutil, subprocess, sys, threading, time, urllib.parse
S, AK, SK = os.environ["S"], "k", "kkkkkkkk"
PORT = int(os.environ.get("PORT", "19941"))
def req(m, path, q="", port=PORT):
    t = datetime.datetime.now(datetime.timezone.utc); ad = t.strftime("%Y%m%dT%H%M%SZ"); d = ad[:8]; h = hashlib.sha256(b"").hexdigest(); host = f"127.0.0.1:{port}"
    p = urllib.parse.quote(path, safe="/-_.~")
    cr = f"{m}\n{p}\n{q}\nhost:{host}\nx-amz-content-sha256:{h}\nx-amz-date:{ad}\n\nhost;x-amz-content-sha256;x-amz-date\n{h}"
    sc = f"{d}/us-east-1/s3/aws4_request"; sts = f"AWS4-HMAC-SHA256\n{ad}\n{sc}\n{hashlib.sha256(cr.encode()).hexdigest()}"
    k = ("AWS4" + SK).encode()
    for x in (d, "us-east-1", "s3", "aws4_request"): k = hmac.new(k, x.encode(), hashlib.sha256).digest()
    c = http.client.HTTPConnection("127.0.0.1", port, timeout=60)
    c.request(m, p + ("?" + q if q else ""), headers={"x-amz-content-sha256": h, "x-amz-date": ad, "Authorization": f"AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={hmac.new(k, sts.encode(), hashlib.sha256).hexdigest()}"})
    r = c.getresponse(); b = r.read(); return r.status, b
def alloc(root):
    n = f = 0
    for d, ds, fs in os.walk(root):
        for x in fs + ["."]:
            try: n += os.lstat(os.path.join(d, x)).st_blocks * 512; f += x != "."
            except FileNotFoundError: pass
    return n, f
def serve(z, store, *a):
    p = subprocess.Popen([z, "serve", "-store", store, "-addr", f"127.0.0.1:{PORT}", "-access-key", AK, "-secret-key", SK, *a], stdout=open(f"{S}/w/serve.log", "w"), stderr=subprocess.STDOUT)
    for _ in range(500):
        try:
            if req("GET", "/")[0] == 200: return p
        except OSError: time.sleep(.02)
    raise SystemExit("server did not start")
def use(p):
    f = open(f"/proc/{p.pid}/stat").read().rsplit(")", 1)[1].split()
    io = dict(l.split(": ") for l in open(f"/proc/{p.pid}/io").read().splitlines())
    return (int(f[11]) + int(f[12])) / 100, int(io["write_bytes"])
C = ["-endpoint", f"http://127.0.0.1:{PORT}", "-access-key", AK, "-secret-key", SK]
def bundle(z, tree, name):
    st = f"{S}/w/src-{name}"; shutil.rmtree(st, ignore_errors=True); p = serve(z, st); assert req("PUT", "/b")[0] == 200
    subprocess.run([z, "sync", *C, tree, "s3://b/"], check=True, stdout=subprocess.DEVNULL)
    o = subprocess.run([z, "snapshot", "create", *C, "-json", "s3://b"], check=True, stdout=subprocess.PIPE).stdout.decode()
    sid = re.search(r'"snapshot_id": *"([^"]+)"', o)[1]; p.terminate(); p.wait()
    out = f"{S}/{name}.zs3b"
    if os.path.exists(out): os.remove(out)
    subprocess.run([z, "bundle", "export", "-store", st, "-snapshot", sid, "-out", out], check=True, stdout=subprocess.DEVNULL); shutil.rmtree(st)
    open(f"{S}/{name}.snap", "w").write(sid); sums = {}
    for d, _, fs in os.walk(tree):
        for f in fs: q = os.path.join(d, f); sums[os.path.relpath(q, tree)] = hashlib.sha256(open(q, "rb").read()).hexdigest()
    json.dump(sums, open(f"{S}/{name}.sums", "w")); print(name, len(sums), "objects, bundle", os.path.getsize(out))
def run(name, secs, prep, arm):
    label, z = arm.split("="); st = f"{S}/w/imp-{label}"; shutil.rmtree(st, ignore_errors=True)
    if prep in ("empty", "used"):
        p = serve(z, st)
        if prep == "used": assert req("PUT", "/x")[0] == 200 and req("PUT", "/x/y")[0] == 200
        p.terminate(); p.wait()
    peak, stop = [0], threading.Event()
    def watch():
        while not stop.wait(.1): peak[0] = max(peak[0], alloc(st)[0])
    subprocess.run("sync; echo 3 > /proc/sys/vm/drop_caches", shell=True); th = threading.Thread(target=watch); th.start()
    r0 = resource.getrusage(resource.RUSAGE_CHILDREN); t = time.time()
    p = subprocess.Popen([z, "bundle", "import", "-store", st, "-in", f"{S}/{name}.zs3b"], stdout=subprocess.DEVNULL); _, rc, ru = os.wait4(p.pid, 0); wall = time.time() - t; assert rc == 0
    a, f = alloc(st); row = dict(arm=label, bundle=name, prep=prep, level=json.load(open(st + "/FORMAT.json"))["store_format_version"], bundle_mb=round(os.path.getsize(f"{S}/{name}.zs3b") / 1e6, 1), import_s=round(wall, 2), import_cpu=round(ru.ru_utime + ru.ru_stime, 2), import_rss_mb=ru.ru_maxrss // 1000, import_wr_mb=round(ru.ru_oublock * 512 / 1e6, 1), alloc_mb=round(a / 1e6, 1), files=f)
    if os.environ.get("AGE"): subprocess.run(["find", st + "/chunks", "-type", "f", "-exec", "touch", "-d", "2 days ago", "{}", "+"])  # loose files count as rested
    t = time.time(); p = serve(z, st, "-maintenance", "all", "-maintenance-interval", "2s"); req("PUT", "/live")
    subprocess.run([z, "snapshot", "restore", *C, open(f"{S}/{name}.snap").read(), "s3://live"], check=True, stdout=subprocess.DEVNULL)
    row["usable_s"] = round(wall + time.time() - t, 2); row["restored_mb"] = round(alloc(st)[0] / 1e6, 1); row["trace_mb"] = []
    for _ in range(5): time.sleep(secs / 5); row["trace_mb"].append(round(alloc(st)[0] / 1e6, 1))
    cpu, wr = use(p); row.update(serve_cpu=cpu, serve_wr_mb=round(wr / 1e6, 1), end_files=alloc(st)[1]); stop.set(); th.join(); row["peak_mb"] = round(max(peak[0], a) / 1e6, 1)
    row["exact"] = all(hashlib.sha256(req("GET", "/live/" + k)[1]).hexdigest() == v for k, v in json.load(open(f"{S}/{name}.sums")).items())
    p.terminate(); p.wait(); v = subprocess.run([z, "verify", "-deep", "-store", st], stdout=subprocess.PIPE, stderr=subprocess.STDOUT); row["verify"] = v.returncode == 0
    if not os.environ.get("KEEP"): shutil.rmtree(st)
    print(json.dumps(row), flush=True)
if sys.argv[1] == "bundle": bundle(*sys.argv[2:5])
else:
    for x in sys.argv[5:]: run(sys.argv[2], float(sys.argv[3]), sys.argv[4], x)
