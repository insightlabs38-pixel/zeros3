#!/usr/bin/env python3
"""DF151 held-out comparison. run.py SCRATCH PIN NEW OUT.jsonl  (rules: HOLDOUT.md)"""
import json, os, re, resource, shutil, subprocess, sys, threading, time, urllib.request
S, PIN, NEW, OUT = sys.argv[1:5]
env = dict(os.environ, AWS_ACCESS_KEY_ID="AKIAZEROS3EXAMPLE01", AWS_SECRET_ACCESS_KEY="zeros3exampleSecretKeyForM1TestingOnly01", AWS_REGION="us-east-1")
EP = "http://127.0.0.1:9475"
p = lambda *a: os.path.join(S, *a)
out = open(OUT, "a")
urllib.request.install_opener(urllib.request.build_opener(urllib.request.ProxyHandler({})))

def sh(cmd, **k): return subprocess.run(cmd, shell=isinstance(cmd, str), check=True, env=env, stdout=subprocess.PIPE, text=True, **k).stdout
def rm(*names):
    for n in names: subprocess.run(["rm", "-rf", p(n)])
def du(n): return int(sh(["du", "-sk", p(n)]).split()[0]) << 10 if os.path.exists(p(n)) else 0

def measure(name, arm, rnd, cmd, extra=()):
    """runs the shell command in its own process, so that rusage covers its tree"""
    subprocess.run(["sync"])
    r, w = os.pipe()
    pid = os.fork()
    if pid == 0:
        t = time.time()
        rc = subprocess.run(cmd, shell=True, env=env, cwd=S, stdout=subprocess.DEVNULL, executable="/bin/bash").returncode
        t, u = time.time() - t, resource.getrusage(resource.RUSAGE_CHILDREN)
        os.write(w, json.dumps(dict(case=name, arm=arm, round=rnd, rc=rc, wall=round(t, 3), cpu=round(u.ru_utime + u.ru_stime, 3),
                                    rss_mb=u.ru_maxrss >> 10, wrote_mb=u.ru_oublock >> 11)).encode())
        os._exit(0)
    os.waitpid(pid, 0)
    row = json.loads(os.read(r, 4096)); os.close(r); os.close(w)
    assert row["rc"] == 0, row
    row["staging_mb"] = sum(du(x) for x in extra) >> 20
    return row

def files(src, dst, minimum=0):
    os.makedirs(p(dst))
    for d, _, fs in os.walk(src):
        for f in fs:
            a = os.path.join(d, f)
            if os.path.isfile(a) and not os.path.islink(a) and os.path.getsize(a) >= minimum:
                b = os.path.join(p(dst), os.path.relpath(a, src)); os.makedirs(os.path.dirname(b), exist_ok=True); shutil.copyfile(a, b)

def serve(binary, store):
    q = subprocess.Popen([binary, "serve", "-store", p(store), "-addr", "127.0.0.1:9475"], env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    for _ in range(100):
        try: urllib.request.urlopen(EP, timeout=1); break
        except urllib.error.HTTPError: break
        except Exception: time.sleep(.05)
    return q

def presign(method, key):
    return sh([NEW, "presign", method, "-endpoint", EP, "-bucket", "b", "-key", key]).strip().split()[-1]

def snapshot(): return json.loads(sh([PIN, "snapshot", "create", "-json", "-endpoint", EP, "s3://b"]))["snapshot_id"]

def build():
    files("/usr/lib/python3.12", "py0"); files("/usr/lib/python3.13", "py1")
    files("/opt/node22", "node"); files("/usr/lib/x86_64-linux-gnu", "big", 4 << 20)
    ids = {}
    for case, trees in (("py", ["py0", "py1"]), ("node", ["node"]), ("big", ["big"])):
        q = serve(PIN, "st-" + case)
        sh("curl -s --fail --aws-sigv4 aws:amz:us-east-1:s3 -u $AWS_ACCESS_KEY_ID:$AWS_SECRET_ACCESS_KEY -H 'x-amz-content-sha256: UNSIGNED-PAYLOAD' -X PUT %s/b" % EP)
        ids[case] = []
        for t in trees:
            sh([PIN, "sync", "-endpoint", EP, p(t) + "/", "s3://b/"]); ids[case].append(snapshot())
        q.terminate(); q.wait()
        for i, x in enumerate(ids[case]):
            a = [PIN, "bundle", "export", "-store", p("st-" + case), "-snapshot", x, "-out", p("%s%d.zs3" % (case, i))]
            sh(a + (["-base-snapshot", ids[case][i - 1], "-changes-only"] if i else []))
        last = trees[-1]
        if case == "py": # what the second snapshot holds: the first tree with the second laid over it
            sh(["cp", "-r", p("py0"), p("py-want")]); sh("cp -r %s/. %s/" % (p("py1"), p("py-want")))
        sh("tar -C %s -czf %s ." % (p("py-want" if case == "py" else last), p(case + ".tgz")))
    files("/usr/include", "inc")
    sh("truncate -s 8G %s && mkfs.ext4 -q -d %s %s" % (p("img"), p("inc"), p("img")))
    v = json.loads(sh([PIN, "volume", "import", "-store", p("st-vol"), p("img")]))["volume"]
    blob = open(p("big.tgz"), "rb").read(6 << 20)
    for g in range(3):
        if g:
            for k in range(3):
                part, off = blob[(3 * (g - 1) + k) << 20:][:1 << 20], (g * 700 + k * 1500) << 20
                subprocess.run([PIN, "volume", "write", "-store", p("st-vol"), "-offset", str(off), v], input=part, check=True, stdout=subprocess.DEVNULL)
                with open(p("img"), "r+b") as f: f.seek(off); f.write(part)
        head = json.loads(sh([PIN, "volume", "show", "-store", p("st-vol"), v]))["generation"]
        sh([PIN, "volume", "bundle-export", "-store", p("st-vol"), "-out", p("vol%d.zs3" % g), v] if not g else
           [PIN, "volume", "bundle-export", "-store", p("st-vol"), "-base", str(prev), "-out", p("vol%d.zs3" % g), v])
        prev = head
    ids["vol"] = v
    json.dump(ids, open(p("ids.json"), "w"))
    return ids

def restore(ids, rounds):
    want = {"py": "py-want", "node": "node", "big": "big"}
    for rnd in range(rounds):
        for case in ("py", "node", "big", "vol"):
            n = 3 if case == "vol" else len(ids[case]); fs = " ".join("%s%d.zs3" % (case, i) for i in range(n))
            if case == "vol":
                imp = " && ".join("%s volume bundle-import -store ns vol%d.zs3" % (PIN, i) for i in range(n))
                old, new = "%s && %s volume export -store ns -out o %s" % (imp, PIN, ids["vol"]), "%s bundle extract -out o %s" % (NEW, fs)
                arms = {"pin": old, "new": new, "new-tar": "mkdir o && %s bundle extract -tar - %s | tar -xf - -C o && sync -f o" % (NEW, fs), "pin2": old}
            else:
                id = ids[case][-1]
                imp = " && ".join("%s bundle import -store ns -in %s%d.zs3" % (PIN, case, i) for i in range(n))
                old = "%s && %s snapshot export -store ns -out o %s" % (imp, PIN, id)
                arms = {"pin": old, "new": "%s bundle extract -out o %s" % (NEW, fs),
                        "new-tar": "mkdir o && %s bundle extract -tar - %s | tar -xf - -C o && sync -f o" % (NEW, fs),
                        "tar.gz": "mkdir o && tar -xzf %s.tgz -C o && sync -f o" % case, "pin2": old,
                        "live-pin": "%s snapshot export -store st-%s -out o %s" % (PIN, case, id),
                        "live-new": "%s snapshot export -store st-%s -out o %s" % (NEW, case, id),
                        "live-cp": "cp -r %s o && sync -f o" % want[case]}
            names = list(arms); names = names[rnd:] + names[:rnd]
            for arm in names:
                rm("o", "ns")
                row = measure(case, arm, rnd, arms[arm], ["ns"])
                if case == "vol":
                    f = p("o") if os.path.isfile(p("o")) else p("o", os.listdir(p("o"))[0])
                    sh(["cmp", f, p("img")]); row["result_mb"] = du("o") >> 20
                else:
                    d = subprocess.run(["diff", "-r", "-x", ".zeros3", p("o"), p(want[case])], stdout=subprocess.PIPE, text=True)
                    assert d.returncode == 0, d.stdout[:500]
                print(json.dumps(row), file=out, flush=True)
        rm("o", "ns")

def online(ids):
    q = serve(NEW, "st-py")
    get, put = presign("get", "probe"), presign("put", "probe")
    body = os.urandom(10_000)
    def req(url, data=None): urllib.request.urlopen(urllib.request.Request(url, data=data, method="PUT" if data else "GET")).read()
    req(put, body)
    for arm in ("alone", "tar", "bundle", "alone", "tar", "bundle"):
        lat, stop, n = {"get": [], "put": []}, time.time() + 8, [0, 0]
        def client(kind):
            while time.time() < stop:
                t = time.time(); req(put, body) if kind == "put" else req(get); lat[kind].append(time.time() - t); time.sleep(.002)
        ts = [threading.Thread(target=client, args=(k,)) for k in ("get",) * 4 + ("put",)]
        for t in ts: t.start()
        while arm != "alone" and time.time() < stop:
            if arm == "tar": sh([NEW, "snapshot", "export", "-endpoint", EP, "-tar", p("on"), ids["py"][-1]])
            else: sh([NEW, "bundle", "export", "-endpoint", EP, "-snapshot", ids["py"][-1], "-out", p("on")])
            n[0] += 1; n[1] += os.path.getsize(p("on")); rm("on")
        for t in ts: t.join()
        q3 = lambda v, f: round(1000 * sorted(v)[int(len(v) * f)], 2)
        print(json.dumps(dict(case="online", arm=arm, exports=n[0], export_mb=n[1] >> 20, **{k + "s": len(v) for k, v in lat.items()},
              **{"%s_p%d_ms" % (k, f * 100): q3(v, f) for k, v in lat.items() for f in (.5, .99)})), file=out, flush=True)
    q.terminate(); q.wait()

if __name__ == "__main__":
    ids = json.load(open(p("ids.json"))) if os.path.exists(p("ids.json")) else build()
    if "online" not in sys.argv: restore(ids, 3)
    online(ids)
