#!/usr/bin/env python3
"""DF180 lab with real processes on loopback. lab.py WORK Z3 Z3HASH dev|held
Z3HASH is the engine with poolVoteMin = 2: no store is ever chosen for what it has. All stores lie on one disk: bytes and mechanism, no availability."""
import atexit, datetime, hashlib, hmac, http.client, json, os, shutil, subprocess, sys, tarfile, time, urllib.parse, urllib.request
from concurrent.futures import ThreadPoolExecutor

W, Z, ZHASH, SET = sys.argv[1:5]
SETS = {
    "dev": {"django": [["4.2.11", "4.2.13", "4.2.16"], ["5.0.6", "5.0.8"], ["5.1.1", "5.1.3"]],
            "requests": [["2.31.0"], ["2.32.0", "2.32.3"]], "flask": [["2.3.2", "2.3.3"], ["3.0.2", "3.0.3"]]},
    "held": {"sympy": [["1.12", "1.12.1"], ["1.13.1", "1.13.3"]], "sqlalchemy": [["1.4.50", "1.4.52", "1.4.54"], ["2.0.30", "2.0.34", "2.0.36"]],
             "networkx": [["3.1"], ["3.2", "3.2.1"], ["3.3"]], "matplotlib": [["3.8.2", "3.8.4"], ["3.9.0", "3.9.2"]], "twisted": [["23.8.0", "23.10.0"], ["24.3.0", "24.7.0"]]},
}[SET]
TREE = {"dev": "flask", "held": "networkx"}[SET]  # also kept as a file tree with generations
DISK = {"dev": "requests", "held": "twisted"}[SET]  # also as an ext4 image, a volume
ENV = dict(os.environ, AWS_ACCESS_KEY_ID="AKIALAB180LAB180LABX", AWS_SECRET_ACCESS_KEY="lab180" * 6, NO_PROXY="127.0.0.1", no_proxy="127.0.0.1")
PORT = [19180]


def fetch(p, v):
    d = f"{W}/src/{p}-{v}"
    if os.path.isdir(d):
        return
    meta = json.load(urllib.request.urlopen(f"https://pypi.org/pypi/{p}/{v}/json", timeout=60))
    u = [x for x in meta["urls"] if x["packagetype"] == "sdist"][0]
    raw = urllib.request.urlopen(u["url"], timeout=300).read()
    assert hashlib.sha256(raw).hexdigest() == u["digests"]["sha256"]
    os.makedirs(f"{W}/dl", exist_ok=True)
    open(f"{W}/dl/{p}-{v}.tgz", "wb").write(raw)
    with tarfile.open(f"{W}/dl/{p}-{v}.tgz") as t:
        t.extractall(d + ".new", filter="data")
    (top,) = os.listdir(d + ".new")
    os.rename(f"{d}.new/{top}", d)


def run(*a, z=None, code=(0,)):
    t = time.monotonic()
    r = subprocess.run([z or Z, *a], env=ENV, capture_output=True, text=True)
    if r.returncode not in code:
        sys.exit(f"{a}: {r.returncode} {r.stderr[-1500:]}")
    return r.stdout, time.monotonic() - t


class S3:
    def __init__(self, port):
        self.host, self.secret, self.c = f"127.0.0.1:{port}", ENV["AWS_SECRET_ACCESS_KEY"], None

    def call(self, method, path, body=b"", query=None, ok=(200, 204)):
        q = "&".join(f"{urllib.parse.quote(k, safe='')}={urllib.parse.quote(str(v), safe='')}" for k, v in sorted((query or {}).items()))
        now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
        sha = hashlib.sha256(body).hexdigest()
        head = {"host": self.host, "x-amz-content-sha256": sha, "x-amz-date": now}
        signed = ";".join(sorted(head))
        canon = "\n".join([method, urllib.parse.quote(path), q, "".join(f"{k}:{head[k]}\n" for k in sorted(head)), signed, sha])
        scope = f"{now[:8]}/us-east-1/s3/aws4_request"
        k = ("AWS4" + self.secret).encode()
        for p in scope.split("/"):
            k = hmac.new(k, p.encode(), hashlib.sha256).digest()
        sig = hmac.new(k, f"AWS4-HMAC-SHA256\n{now}\n{scope}\n{hashlib.sha256(canon.encode()).hexdigest()}".encode(), hashlib.sha256).hexdigest()
        head["authorization"] = "AWS4-HMAC-SHA256 Credential=" + ENV["AWS_ACCESS_KEY_ID"] + f"/{scope}, SignedHeaders={signed}, Signature={sig}"
        if self.c is None:
            self.c = http.client.HTTPConnection(self.host, timeout=120)
        self.c.request(method, urllib.parse.quote(path) + ("?" + q if q else ""), body, head)
        r = self.c.getresponse()
        data = r.read()
        if r.status not in ok:
            raise RuntimeError(f"{method} {path}: {r.status} {data[:300]!r}")
        return data


class Server:
    def __init__(self, dir, z=None):
        self.dir, self.port, self.z = dir, PORT[0], z or Z
        PORT[0] += 1
        os.makedirs(os.path.dirname(dir), exist_ok=True)
        self.start()

    def start(self):
        self.p = subprocess.Popen([self.z, "serve", "-store", self.dir, "-addr", f"127.0.0.1:{self.port}"], env=ENV, stdout=subprocess.DEVNULL, stderr=open(self.dir + ".log", "ab"))
        atexit.register(lambda p=self.p: p.poll() is None and p.kill())
        self.url = f"http://127.0.0.1:{self.port}"
        for _ in range(500):
            if subprocess.run([Z, "probe", "-endpoint", self.url], env=ENV, capture_output=True).returncode == 0:
                return
            time.sleep(0.02)
        sys.exit("no server")

    def stop(self):
        self.p.terminate()
        self.p.wait(60)


def du(*dirs):
    return sum(int(subprocess.run(["du", "-s", "-B1", d], capture_output=True, text=True).stdout.split()[0]) for d in dirs)


def tree_sum(d):
    out = {}
    for base, _, files in os.walk(d):
        if "/.zeros3" in base:
            continue
        for f in files:
            p = os.path.join(base, f)
            if not os.path.islink(p):
                out[os.path.relpath(p, d)] = hashlib.sha256(open(p, "rb").read()).hexdigest()
    return out


def settle(dir):
    """What a stopped store takes once its maintenance has nothing left to do."""
    for c in (["gc", "-store", dir], ["compact", "-store", dir], ["repack", "-store", dir], ["gc", "-store", dir]):
        subprocess.run([Z, *c], env=ENV, capture_output=True)
    return du(dir)


def source():
    """One store with everything; returns its roots in the order in which they were made, and what they must give back."""
    d = f"{W}/source"
    names = f"{W}/roots.json"
    if os.path.exists(names):
        return d, json.load(open(names))
    roots = []
    for p in (TREE, DISK):
        vs = [v for b in SETS[p] for v in b]
        uid = None
        for i, v in enumerate(vs):
            src = f"{W}/src/{p}-{v}"
            if p == TREE:
                if uid is None:
                    uid = json.loads(run("tree", "create", "-store", d)[0])["tree"]
                run("tree", "sync", "-store", d, "-checksum", src, uid)
                roots.append([f"tree:{uid}@{json.loads(run('tree', 'show', '-store', d, uid)[0])['generation']}", f"{p}-{v}"])
            else:
                img = f"{W}/img-{i}"
                with open(img, "wb") as f:
                    f.truncate(96 << 20)
                subprocess.run(["mke2fs", "-q", "-t", "ext4", "-E", "hash_seed=01234567-89ab-cdef-0123-456789abcdef,root_owner=0:0,lazy_itable_init=0", "-U", "01234567-89ab-cdef-0123-456789abcdef", "-d", src, img], check=True)
                out = json.loads(run("volume", "import", "-store", d, img)[0])
                roots.append([f"volume:{out['volume']}@{out['generation']}", "img:" + hashlib.sha256(open(img, "rb").read()).hexdigest()])
                os.remove(img)
    s = Server(d)
    order = max(len(b) for bs in SETS.values() for b in bs)
    for i in range(order):
        for p, bs in SETS.items():
            for b in bs:
                if i < len(b):
                    bucket = f"{p}-{b[0].rsplit('.', 1)[0].replace('.', '-') if b[0].count('.') > 1 else b[0].replace('.', '-')}"
                    c = S3(s.port)
                    if i == 0:
                        c.call("PUT", "/" + bucket)
                    else:
                        for f in set(tree_sum(f"{W}/src/{p}-{b[i - 1]}")) - set(tree_sum(f"{W}/src/{p}-{b[i]}")):
                            c.call("DELETE", f"/{bucket}/{f}")
                    run("sync", "-endpoint", s.url, f"{W}/src/{p}-{b[i]}", f"s3://{bucket}/")
                    out = run("snapshot", "create", "-endpoint", s.url, f"s3://{bucket}/")[0]
                    roots.append(["snapshot:" + [w for w in out.replace('"', " ").split() if len(w) == 36 and w.count("-") == 4][0], f"{p}-{b[i]}"])
    s.stop()
    json.dump(roots, open(names, "w"))
    return d, roots


def check(store, roots):
    """Every root, exported from a stopped store, against the files it was made of."""
    def one(r):
        name, want = r
        kind, id = name.split(":")
        out = f"{W}/check-{id.replace('@', '-')}"
        if kind == "snapshot":
            run("snapshot", "export", "-store", store, "-out", out, "-catalog", id)
        elif kind == "tree":
            run("tree", "export", "-store", store, "-gen", id.split("@")[1], "-out", out, id.split("@")[0])
        else:
            run("volume", "export", "-store", store, "-gen", id.split("@")[1], "-out", out, id.split("@")[0])
            ok = "img:" + hashlib.sha256(open(out, "rb").read()).hexdigest() == want
            os.remove(out)
            return ok
        ok = tree_sum(out) == tree_sum(f"{W}/src/{want}")
        shutil.rmtree(out)
        return ok
    return sum(one(r) for r in roots)


def arm(label, src, roots, n, z, rnd):
    base = f"{W}/{label}-{rnd}"
    shutil.rmtree(base, ignore_errors=True)
    S = [Server(f"{base}/{chr(97 + i)}", z) for i in range(n)]
    run("pool", "create", "-name", "lab", "-allow-shared-device", *[f"{chr(97 + i)}={x.url}" for i, x in enumerate(S)], z=z)
    s = Server(src)
    out, t = run("pool", "put", "-at", S[0].url, "-from", s.url, *[r[0] for r in roots], z=z)
    puts = json.loads(out)
    out, t2 = run("pool", "put", "-at", S[0].url, "-from", s.url, *[r[0] for r in roots], z=z)
    s.stop()
    row = dict(arm=label, round=rnd, stores=n, put_s=round(t, 2), again_s=round(t2, 2), sent=sum(m["bytes_sent"] for p in puts for m in p.get("moved", [])),
               read_back=sum(m["verified_bytes"] for p in puts for m in p.get("moved", [])))
    st, t = run("pool", "status", "-at", S[0].url, z=z)
    st = json.loads(st)
    row.update(status_s=round(t, 2), whole=st["whole"], lineages=[m["lineages"] for m in st["members"]])
    st, t = run("pool", "status", "-deep", "-at", S[0].url, z=z)
    row.update(deep_s=round(t, 2), deep_read=sum(m.get("read_bytes", 0) for m in json.loads(st)["members"]))
    for x in S:
        x.stop()
    kept = [f"{base}/kept-{i}" for i in range(n)]
    for x, k in zip(S, kept):
        subprocess.run(["cp", "-a", x.dir, k], check=True)
    use = [settle(k) for k in kept]
    row.update(settled=sum(use), fullest=round(max(use) / (sum(use) / n), 3))
    for k in kept:
        shutil.rmtree(k)
    for x in S:
        x.start()
    if n > 2:  # the fullest member but the home goes, for good
        i = max(range(1, n), key=lambda i: du(S[i].dir))
        S[i].stop()
        shutil.rmtree(S[i].dir)
        run("pool", "lost", "-at", S[0].url, chr(97 + i), z=z)
        out, t = run("pool", "repair", "-at", S[0].url, z=z)
        row.update(repair_s=round(t, 2), repair_sent=sum(m["bytes_sent"] for m in json.loads(out)))
    else:
        S[0].stop()  # the home, and the source's only neighbour
        shutil.rmtree(S[0].dir)
        i = 0
    fresh = Server(f"{base}/fresh", z)
    at = S[0 if i else 1].url
    out, t = run("pool", "get", "-at", at, "-to", fresh.url, z=z)
    row.update(get_s=round(t, 2), get_sent=sum(m["bytes_sent"] for m in json.loads(out)))
    for j, x in enumerate(S):
        if j != i:
            x.stop()
    fresh.stop()
    row.update(restored=check(f"{base}/fresh", roots), of=len(roots))
    run("verify", "-deep", "-store", f"{base}/fresh")
    shutil.rmtree(base)
    print(json.dumps(row), flush=True)


def incumbents(src, roots, rnd):
    """The same promise, that any one device may go, by means that the pin has: a copy of the directory, and domains."""
    c, z = f"{W}/inc-{rnd}", None
    shutil.rmtree(c, ignore_errors=True)
    os.makedirs(c)
    t = time.monotonic()
    subprocess.run(["cp", "-a", src, f"{c}/a"], check=True)
    subprocess.run(["sync", "-f", c], check=True)
    cp = time.monotonic() - t
    one = settle(f"{c}/a")
    _, deep = run("verify", "-deep", "-store", f"{c}/a")
    print(json.dumps(dict(arm="cp of the store", round=rnd, stores=2, put_s=round(cp + deep, 2), settled=2 * one, sent=du(src))), flush=True)
    for label, doms, extra in (("domains 1+1", 2, []), ("domains 2+1", 3, ["-m", "1"])):
        s = f"{c}/p{doms}"
        subprocess.run(["cp", "-a", f"{c}/a", s], check=True)
        ds = [f"{c}/{label.replace(' ', '')}-{i}" for i in range(doms)]
        for d in ds:
            os.makedirs(d)
        _, t1 = run("protect", "init", "-store", s, "-allow-shared-device", *extra, *[x for d in ds for x in ("-domain", d)])
        _, t2 = run("protect", "sync", "-store", s)
        shutil.rmtree(ds[0])
        _, t3 = run("protect", "restore", *[x for d in ds[1:] for x in ("-domain", d)], f"{c}/back{doms}")
        ok = check(f"{c}/back{doms}", roots)
        print(json.dumps(dict(arm=label, round=rnd, stores=1 + doms, put_s=round(t1 + t2, 2), settled=du(s) + du(*ds[1:]) * doms // (doms - 1), get_s=round(t3, 2), restored=ok, of=len(roots))), flush=True)
    shutil.rmtree(c)


if __name__ == "__main__":
    os.makedirs(f"{W}/src", exist_ok=True)
    with ThreadPoolExecutor(6) as ex:
        list(ex.map(lambda x: fetch(*x), [(p, v) for p, bs in SETS.items() for b in bs for v in b]))
    src, roots = source()
    if len(sys.argv) > 5 and sys.argv[5] == "source":
        print(src, len(roots))
        sys.exit()
    for rnd in range(int(sys.argv[5]) if len(sys.argv) > 5 else 1):
        arms = [("pool of 2", 2, Z), ("pool of 4", 4, Z), ("pool of 4, by hash", 4, ZHASH)]
        incumbents(src, roots, rnd)
        for a in arms[rnd % 3:] + arms[:rnd % 3]:
            arm(a[0], src, roots, a[1], a[2], rnd)
