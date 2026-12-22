#!/usr/bin/env python3
"""quiet.py OUT.jsonl WORK FAMILY_DIR MEDIA_MB LABEL=BIN..: a store of incompressible media with one small active family.
Phases: load (media + first release), one release at a time (the slices of the family only), one unrelated 1 KiB PUT,
restart, second restart. Each phase reports the server's CPU seconds and MB read (rchar) until optimization is quiet."""
import datetime, glob, hashlib, hmac, http.client, json, os, random, shutil, subprocess, sys, time
AK, SK, PORT = "DF128ACCESSKEY000000", "df128secretkey000000000000000000000000000", 19855
def req(m, path, body=b""):
    t = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ"); d = t[:8]; h = hashlib.sha256(body).hexdigest(); host = f"127.0.0.1:{PORT}"
    can = f"{m}\n{path}\n\nhost:{host}\nx-amz-content-sha256:{h}\nx-amz-date:{t}\n\nhost;x-amz-content-sha256;x-amz-date\n{h}"
    sc = f"{d}/us-east-1/s3/aws4_request"; k = ("AWS4" + SK).encode()
    for p in sc.split("/"): k = hmac.new(k, p.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, f"AWS4-HMAC-SHA256\n{t}\n{sc}\n{hashlib.sha256(can.encode()).hexdigest()}".encode(), hashlib.sha256).hexdigest()
    c = http.client.HTTPConnection("127.0.0.1", PORT, timeout=600)
    c.request(m, path, body, {"Host": host, "x-amz-date": t, "x-amz-content-sha256": h, "Authorization": f"AWS4-HMAC-SHA256 Credential={AK}/{sc}, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature={sig}"})
    r = c.getresponse(); b = r.read(); c.close(); return r.status, b
def start(b, store, log):
    p = subprocess.Popen([b, "serve", "-addr", f"127.0.0.1:{PORT}", "-store", store, "-access-key", AK, "-secret-key", SK, "-maintenance", "optimize", "-maintenance-interval", "0", "-optimize-settle", "1s", "-maintenance-keep-versions", "0"], stdout=log, stderr=log)
    while True:
        try:
            if req("GET", "/")[0] == 200: return p
        except OSError: time.sleep(.01)
def use(p):
    f = open(f"/proc/{p.pid}/stat").read().rsplit(")", 1)[1].split(); io = dict(l.split(": ") for l in open(f"/proc/{p.pid}/io").read().splitlines())
    return (int(f[11]) + int(f[12])) / 100, int(io["rchar"]) / 1e6
def quiet():
    n = 0
    while True:
        st = json.loads(req("GET", "/_zeros3/v1/maintenance")[1]); o = st.get("optimize", {})
        if not st.get("running") and not o.get("running"):
            if n and not o.get("pending_families") and not o.get("pending_whole_store") and "continue_at" not in st: return
            time.sleep(1.1); req("POST", "/_zeros3/v1/maintenance"); n += 1
        time.sleep(.05)
out, work, fam, mb, arms = sys.argv[1], sys.argv[2], sorted(glob.glob(sys.argv[3] + "/*")), int(sys.argv[4]), [a.split("=", 1) for a in sys.argv[5:]]
for label, b in arms:
    shutil.rmtree(work, ignore_errors=True); os.makedirs(work); log = open(work + "/log", "w"); store = work + "/store"
    p = start(b, store, log); assert req("PUT", "/b")[0] == 200
    rows = []
    def phase(name, fn=None):
        global p
        u = use(p) if name[:7] != "restart" else (0, 0)
        if fn: fn()
        quiet(); v = use(p); rows.append((name, v[0] - u[0], v[1] - u[1]))
    r = random.Random(128)
    def load():
        for i in range(mb): assert req("PUT", f"/b/media/{i:05d}", r.randbytes(1 << 20))[0] == 200
        assert req("PUT", "/b/rel/00", open(fam[0], "rb").read())[0] == 200
    phase("load", load)
    for i, f in enumerate(fam[1:5], 1): phase(f"release{i}", lambda: req("PUT", f"/b/rel/{i:02d}", open(f, "rb").read()))
    phase("small", lambda: req("PUT", "/b/note/x", b"n" * 1024))
    for n in (1, 2):
        p.terminate(); p.wait(); p = start(b, store, log); phase(f"restart{n}")
    p.terminate(); p.wait()
    v = subprocess.run([b, "verify", "-store", store, "-deep"], capture_output=True); assert v.returncode == 0, v.stdout[-300:]
    print(label, " ".join("%s %.2fs/%.0fMB" % x for x in rows), flush=True)
    open(out, "a").write(json.dumps(dict(arm=label, media_mb=mb, phases=rows)) + "\n")
    shutil.rmtree(work)
