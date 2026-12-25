#!/usr/bin/env python3
"""DF186 lab. lab.py WORKDIR PIN NEW LOAD WHAT [REPS]; WHAT: small, fair, held, attach. One server at a time, arms in turn,
the order turned round each time; every arm starts from an empty directory. JSON lines to standard output."""
import json, os, shutil, signal, subprocess, sys, time
work, pin, new, load, what = sys.argv[1:6]
reps = int(sys.argv[6]) if len(sys.argv) > 6 else 3
ADDR = "127.0.0.1:9861"
env = dict(os.environ, AWS_ACCESS_KEY_ID="test", AWS_SECRET_ACCESS_KEY="testsecret")

class Server:
    def __init__(self, binary, d, policy=None, args=()):
        a = [binary, "serve", "-store", d, "-addr", ADDR, *args]
        if policy:
            p = os.path.join(work, "budgets.json")
            json.dump({"version": 1, "scopes": policy}, open(p, "w"))
            a += ["-budgets", p]
        self.t0 = time.time()
        self.log = open(os.path.join(work, "server.log"), "w+")
        self.p = subprocess.Popen(a, env=env, stderr=self.log, stdout=self.log)
        while "listening on" not in open(self.log.name).read():
            if self.p.poll() is not None:
                raise SystemExit(open(self.log.name).read())
            time.sleep(0.002)
        self.start = time.time() - self.t0
    def cpu(self):
        f = open(f"/proc/{self.p.pid}/stat").read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")
    def mem(self, what="VmHWM"):
        for l in open(f"/proc/{self.p.pid}/status"):
            if l.startswith(what): return int(l.split()[1]) / 1024
    def stop(self):
        self.p.send_signal(signal.SIGTERM); self.p.wait(60)

def client(*a):
    return subprocess.run([load, a[0], "-addr", ADDR, *a[1:]], capture_output=True, text=True, check=True).stdout

def status(binary):
    return json.loads(subprocess.run([binary, "budgets", "status", "-endpoint", "http://" + ADDR], env=env, capture_output=True, text=True, check=True).stdout)

def lanes(name, arms, spec, secs):
    for rep in range(reps):
        for arm in (list(arms) if rep % 2 == 0 else list(arms)[::-1]):
            binary, policy, args = arms[arm]
            d = os.path.join(work, "s"); shutil.rmtree(d, ignore_errors=True)
            s = Server(binary, d, policy, args)
            c0 = s.cpu(); r = json.loads(client("lanes", "-secs", str(secs), json.dumps(spec)))
            out = {"set": name, "arm": arm, "rep": rep, "cpu": round(s.cpu() - c0, 2), "peak_mb": round(s.mem()), "lanes": r}
            if policy: out["budgets"] = [{k: v for k, v in x.items() if k in ("name", "used", "refused", "deferred")} for x in status(binary)["scopes"]]
            s.stop(); print(json.dumps(out), flush=True)

big = 1 << 40
MiB = 1 << 20
if what == "small":  # what accounting costs where nothing is refused
    pol = [{"name": "a", "members": ["a"], "max_bytes": big, "max_objects": big, "max_retained_bytes": big, "max_staged_bytes": big}, {"name": "rest", "members": ["*"], "max_bytes": big}]
    lanes("small", {"pin": (pin, None, ()), "pin2": (pin, None, ()), "new": (new, None, ()), "new+budget": (new, pol, ())},
          [{"name": "mix", "bucket": "a", "op": "mix", "size": 4096, "conc": 16, "keys": 2000}], 5)
elif what in ("fair", "held"):  # a bulk writer beside small tenants, with maintenance
    if what == "fair":
        spec = [{"name": "bulk", "bucket": "bulk", "op": "put", "size": 16 * MiB, "conc": 32, "keys": 40},
                {"name": "small", "bucket": "small", "op": "put", "size": 4096, "conc": 4, "keys": 500},
                {"name": "read", "bucket": "read", "op": "get", "size": 65536, "conc": 4, "keys": 200}]
    else:  # other sizes and counts, not looked at before the engine was final
        spec = [{"name": "bulk", "bucket": "bulk", "op": "put", "size": 5 * MiB, "conc": 48, "keys": 60},
                {"name": "bulk2", "bucket": "bulk2", "op": "put", "size": 40 * MiB, "conc": 6, "keys": 6},
                {"name": "small", "bucket": "small", "op": "mix", "size": 20000, "conc": 6, "keys": 300},
                {"name": "read", "bucket": "read", "op": "get", "size": MiB, "conc": 2, "keys": 50}]
    share = lambda n: {"name": n, "members": [n]}
    res = [dict(share("small"), reserved_uploads=2), share("bulk")]
    cap = [dict(share("small"), reserved_uploads=2), dict(share("bulk"), max_uploads=4)]
    m = ("-maintenance", "gc", "-maintenance-interval", "3s", "-maintenance-keep-versions", "0")
    lanes(what, {"pin": (pin, None, m), "pin2": (pin, None, m), "new": (new, None, m), "reserve": (new, res, m), "reserve+cap4": (new, cap, m)}, spec, 8)
elif what == "attach":  # start and scan of a namespace
    for n in (100000, 400000):
        d = os.path.join(work, "s"); shutil.rmtree(d, ignore_errors=True)
        s = Server(new, d); client("fill", "-bucket", "a", "-n", str(n), "-size", "300", "-conc", "64"); s.stop()
        for rep in range(3):
            for arm, pol in (("none", None), ("bytes", [{"name": "a", "members": ["a"], "max_bytes": big}]), ("unique", [{"name": "a", "members": ["a"], "max_unique_bytes": big}])):
                s = Server(new, d, pol); out = {"set": "attach", "objects": n, "arm": arm, "rep": rep, "start_ms": round(1000 * s.start)}
                if arm == "unique":
                    while status(new)["measurements"] == 0: time.sleep(0.05)
                    out["scan_ms"] = status(new)["measure_ms"]
                time.sleep(0.2); out["peak_mb"] = round(s.mem()); s.stop(); print(json.dumps(out), flush=True)
