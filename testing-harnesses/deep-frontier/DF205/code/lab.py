#!/usr/bin/env python3
"""lab.py WORK NEW PIN dev|held ROUNDS: see HOLDOUT.md. One row per run goes to stdout as JSON."""
import atexit, datetime, hashlib, hmac, http.client, io, json, os, random, shutil, signal, subprocess, sys, time, urllib.parse, urllib.request, uuid, zipfile

SETS = {"dev": ([("golang.org/x/tools", "v0.20.0", "v0.21.0"), ("golang.org/x/net", "v0.24.0", "v0.25.0"), ("golang.org/x/text", "v0.14.0", "v0.15.0")], 1 << 30),
        "held": ([("k8s.io/apiserver", "v0.31.0", "v0.31.1"), ("github.com/aws/aws-sdk-go", "v1.55.0", "v1.55.5"), ("github.com/cockroachdb/pebble", "v1.1.1", "v1.1.2")], 2 << 30)}
KEY, SECRET, REGION = "testkey", "testsecret0123456789", "us-east-1"
ENV = dict(os.environ, AWS_ACCESS_KEY_ID=KEY, AWS_SECRET_ACCESS_KEY=SECRET, AWS_REGION=REGION)


class Client:  # an independent client: its own signing, one connection
    def __init__(self, port):
        self.port, self.c, self.got = port, http.client.HTTPConnection("127.0.0.1", port), 0

    def do(self, method, path, q=None, body=b"", headers=None, ok=(200, 206)):
        now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
        qs = "&".join("%s=%s" % (urllib.parse.quote(k, safe="-_.~"), urllib.parse.quote(str(v), safe="-_.~")) for k, v in sorted((q or {}).items()))
        path = urllib.parse.quote(path, safe="/-_.~")
        h = {"host": "127.0.0.1:%d" % self.port, "x-amz-date": now, "x-amz-content-sha256": hashlib.sha256(body).hexdigest()}
        names = ";".join(sorted(h))
        canon = "\n".join([method, path, qs, "".join("%s:%s\n" % (k, h[k]) for k in sorted(h)), names, h["x-amz-content-sha256"]])
        scope = "%s/%s/s3/aws4_request" % (now[:8], REGION)
        k = ("AWS4" + SECRET).encode()
        for x in (now[:8], REGION, "s3", "aws4_request"):
            k = hmac.new(k, x.encode(), hashlib.sha256).digest()
        sig = hmac.new(k, "\n".join(["AWS4-HMAC-SHA256", now, scope, hashlib.sha256(canon.encode()).hexdigest()]).encode(), hashlib.sha256).hexdigest()
        h["Authorization"] = "AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s" % (KEY, scope, names, sig)
        h.update(headers or {})
        self.c.request(method, path + ("?" + qs if qs else ""), body, h)
        r = self.c.getresponse()
        b = r.read()
        self.got += len(b)
        if r.status not in ok:
            raise SystemExit("%s %s: %d %s" % (method, path, r.status, b[:400]))
        return b

    def view(self, members, **kw):
        return json.loads(self.do("POST", "/_zeros3/v1/view", body=json.dumps(dict({"version": 1, "view": str(uuid.uuid4()), "members": members}, **kw)).encode()))

    def reads(self, view, reads):
        b = self.do("POST", "/_zeros3/v1/view/read", {"view": view}, json.dumps({"reads": [dict(path=p, offset=o, length=n) for p, o, n in reads]}).encode())
        n = int.from_bytes(b[:4], "big")
        at, out = 4 + n, []
        for r in json.loads(b[4:at])["results"]:
            assert "error" not in r, r
            out.append(b[at:at + r["length"]])
            at += r["length"]
        assert at == len(b)
        return out


class Server:
    def __init__(self, z, store, port):
        self.log = open(store + ".log", "ab")
        self.p = subprocess.Popen([z, "serve", "-store", store, "-addr", "127.0.0.1:%d" % port, "-access-key", KEY, "-secret-key", SECRET], env=ENV, stdout=self.log, stderr=self.log)
        atexit.register(self.p.kill)
        self.url, self.port = "http://127.0.0.1:%d" % port, port
        for _ in range(500):
            try:
                http.client.HTTPConnection("127.0.0.1", port).request("GET", "/")
                break
            except OSError:
                time.sleep(0.01)

    def cost(self):
        f = open("/proc/%d/stat" % self.p.pid).read().rsplit(")", 1)[1].split()
        io_ = dict(l.split(": ") for l in open("/proc/%d/io" % self.p.pid).read().splitlines())
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK"), int(io_["wchar"]), int(io_["write_bytes"])  # wchar has sockets in it

    def stop(self):
        self.p.send_signal(signal.SIGTERM)
        self.p.wait()


def run(*a, **kw):
    r = subprocess.run([str(x) for x in a], env=ENV, stdout=subprocess.PIPE, stderr=subprocess.PIPE, **kw)
    if r.returncode:
        raise SystemExit("%s: %s" % (" ".join(map(str, a)), r.stderr.decode()[-800:]))
    return r.stdout


def files(top):
    for d, ds, fs in os.walk(top):
        for f in fs:
            p = os.path.join(d, f)
            yield os.path.relpath(p, top), p


def du(top):
    return sum(os.lstat(os.path.join(d, x)).st_blocks * 512 for d, ds, fs in os.walk(top) for x in ds + fs)


def fetch(w, mods, size):
    for i, (mod, *vs) in enumerate(mods):
        for k, v in enumerate(vs):
            d = os.path.join(w, "src", "%d-%d" % (i, k))
            if os.path.isdir(d):
                continue
            b = urllib.request.urlopen("https://proxy.golang.org/%s/@v/%s.zip" % (mod, v)).read()
            print(mod, v, len(b), hashlib.sha256(b).hexdigest(), file=sys.stderr, flush=True)
            pre = "%s@%s/" % (mod, v)
            with zipfile.ZipFile(io.BytesIO(b)) as z:
                for n in z.namelist():
                    rel = os.path.normpath(n[len(pre):])
                    assert n.startswith(pre) and not rel.startswith(("..", "/"))
                    p = os.path.join(d, rel)
                    os.makedirs(os.path.dirname(p), exist_ok=True)
                    open(p, "wb").write(z.read(n))
    for k in range(2):
        img = os.path.join(w, "src", "disk%d.img" % k)
        if not os.path.exists(img):
            with open(img + ".new", "wb") as f:
                f.truncate(size)
            run("mkfs.ext4", "-q", "-F", "-U", "11111111-2222-3333-4444-555555555555", "-E", "hash_seed=11111111-2222-3333-4444-555555555555,lazy_itable_init=0",
                "-d", os.path.join(w, "src", "2-%d" % k), img + ".new")
            os.rename(img + ".new", img)


class App:
    """The three roots on a server, moved to a release by their own interfaces."""
    def __init__(self, w, z, srv, state=None):
        self.w, self.z, self.srv, self.c = w, z, srv, Client(srv.port)
        self.have = {}
        if state:
            self.tree, self.vol = state
            self.have = {rel: open(p, "rb").read() for rel, p in files(os.path.join(w, "src", "0-0"))}

    def docs(self, k):
        now = {rel: open(p, "rb").read() for rel, p in files(os.path.join(self.w, "src", "0-%d" % k))}
        for rel, b in now.items():
            if self.have.get(rel) != b:
                self.c.do("PUT", "/shop/docs/" + rel, body=b)
        for rel in set(self.have) - set(now):
            self.c.do("DELETE", "/shop/docs/" + rel, ok=(204,))
        self.have = now

    def disk(self, k):
        old = open(os.path.join(self.w, "src", "disk%d.img" % (k - 1)), "rb") if k else None
        h = json.loads(self.c.do("POST", "/_zeros3/v1/volume/open", body=json.dumps({"volume": self.vol, "mode": "write"}).encode()))["handle"]
        with open(os.path.join(self.w, "src", "disk%d.img" % k), "rb") as f:
            at, end = 0, os.fstat(f.fileno()).st_size
            while at < end:
                if not old:
                    try:
                        at = os.lseek(f.fileno(), at, os.SEEK_DATA) // (4 << 20) * (4 << 20)
                    except OSError:
                        break
                f.seek(at)
                b = f.read(4 << 20)
                if old:
                    old.seek(at)
                    a = old.read(4 << 20)
                    for o in range(0, len(b), 65536):
                        if a[o:o + 65536] != b[o:o + 65536]:
                            self.c.do("PUT", "/_zeros3/v1/volume/write", {"handle": h, "offset": at + o}, b[o:o + 65536])
                elif b.strip(b"\0"):
                    self.c.do("PUT", "/_zeros3/v1/volume/write", {"handle": h, "offset": at}, b)
                at += 4 << 20
        self.c.do("POST", "/_zeros3/v1/volume/close", {"handle": h})

    def load(self, size):
        self.c.do("PUT", "/shop")
        self.vol = json.loads(self.c.do("POST", "/_zeros3/v1/volume/create", body=json.dumps({"size": size}).encode()))["volume"]
        r = json.loads(run(self.z, "tree", "import", "-endpoint", self.srv.url, os.path.join(self.w, "src", "1-0")))
        self.tree = r["root"]["tree"] if "root" in r else r["tree"]
        self.docs(0)
        self.disk(0)

    def advance(self):
        self.docs(1)
        run(self.z, "tree", "sync", "-endpoint", self.srv.url, os.path.join(self.w, "src", "1-1"), self.tree)
        self.disk(1)


def ranges(w, n, seed):
    rng = random.Random(seed)
    a = sorted(("docs/" + r, p) for r, p in files(os.path.join(w, "src", "0-0")))
    b = sorted(("conf/" + r, p) for r, p in files(os.path.join(w, "src", "1-0")))
    img = os.path.join(w, "src", "disk0.img")
    data = []
    with open(img, "rb") as f:
        at = 0
        while True:
            try:
                lo = os.lseek(f.fileno(), at, os.SEEK_DATA)
            except OSError:
                break
            at = os.lseek(f.fileno(), lo, os.SEEK_HOLE)
            data.append((lo, at))
    out = []
    for i in range(n):
        if i % 3 == 2:
            lo, hi = rng.choice(data)
            name, p, off = "disk.img", img, rng.randrange(lo, hi)
        else:
            name, p = rng.choice([a, b][i % 3])
            off = rng.randrange(max(1, os.path.getsize(p)))
        with open(p, "rb") as f:
            f.seek(off)
            want = f.read(4096)
        out.append(((name, off, 4096), want))
    return out


def same(w, got):
    n = 0
    for m, src in (("docs", "0-0"), ("conf", "1-0")):
        want = dict(files(os.path.join(w, "src", src)))
        have = {r: p for r, p in files(os.path.join(got, m)) if not r.startswith(".zeros3/")}
        assert set(want) == set(have), (m, len(want), len(have))
        for r in want:
            assert open(want[r], "rb").read() == open(have[r], "rb").read(), r
            n += 1
    run("cmp", os.path.join(w, "src", "disk0.img"), os.path.join(got, "disk.img"))
    return n + 1


def arm(w, z, name, state, port, rnd):
    kind, work = name.split("-")
    store = os.path.join(w, "run")
    shutil.rmtree(store, ignore_errors=True)
    run("cp", "-a", os.path.join(w, "base"), store)
    srv = Server(z, store, port)
    app = App(w, z, srv, state)
    out, arc = os.path.join(w, "out"), os.path.join(w, "arc.tar")
    shutil.rmtree(out, ignore_errors=True)
    if os.path.exists(arc):
        os.remove(arc)
    want = ranges(w, 500, 205 + rnd)
    members = [{"name": "docs", "kind": "snapshot", "bucket": "shop", "prefix": "docs"}, {"name": "conf", "kind": "tree", "id": state[0]}, {"name": "disk", "kind": "volume", "id": state[1]}]
    row = {"arm": name, "round": rnd}
    c0 = srv.cost()
    client = Client(port)
    spent = 0.0  # of the consumer; the writer's time is not in it
    cost = [0.0, 0]
    t = time.time()
    if kind == "view":
        v = client.view(members)
    elif kind == "pin":
        series = json.loads(run(z, "capture", "create", "-endpoint", srv.url, "-name", "app", "docs=s3://shop/docs", "conf=tree:" + state[0], "disk=volume:" + state[1]))["series"]
    spent += time.time() - t
    row["fixed_ms"] = round(spent * 1000, 1)
    c1 = srv.cost()
    app.advance()  # all heads go on
    c2 = srv.cost()
    t = time.time()
    if kind == "view" and work == "few":
        for i in range(0, 500, 50):
            for b, (q, x) in zip(client.reads(v["view"], [q for q, _ in want[i:i + 50]]), want[i:i + 50]):
                assert b == x, q
            row.setdefault("first_ms", round((spent + time.time() - t) * 1000, 1))
        row["sent"] = client.got
    elif kind == "view":
        r = json.loads(run(z, "view", "copy", "-endpoint", srv.url, "-out", out, v["view"]))
        row["sent"] = r["bytes_fetched"]
    elif kind == "pin":
        run(z, "capture", "archive", "-endpoint", srv.url, "-compression", "off", "-out", arc, series)
        run(z, "capture", "restore", "-from", arc, "-out", out, series)
        row["sent"], row["archive"] = os.path.getsize(arc), os.path.getsize(arc)
        if work == "few":
            row["first_ms"] = round((spent + time.time() - t) * 1000, 1)
            for (p, o, n), x in want:
                with open(os.path.join(out, p), "rb") as f:
                    f.seek(o)
                    assert f.read(n) == x, p
    spent += time.time() - t
    if kind != "none":
        row["disk"] = du(out) + (os.path.getsize(arc) if os.path.exists(arc) else 0) if os.path.isdir(out) else 0
        if work == "all":
            row["files_equal"] = same(w, out)
        else:
            row["ranges_equal"] = len(want)
    t = time.time()
    if kind == "view":
        client.do("DELETE", "/_zeros3/v1/view", {"view": v["view"]})
    elif kind == "pin":  # what a capture leaves is taken away by hand: its snapshot, then the series
        snap = [m["id"] for m in json.loads(run(z, "capture", "show", "-endpoint", srv.url, series))["members"] if m["kind"] == "snapshot"][0]
        client.do("DELETE", "/_zeros3/v1/snapshot/delete", {"id": snap}, ok=(200, 204))
    spent += time.time() - t
    c3 = srv.cost()
    row.update(wall_ms=round(spent * 1000, 1), cpu_s=round(c1[0] - c0[0] + c3[0] - c2[0], 2), wrote=c1[2] - c0[2] + c3[2] - c2[2])
    srv.stop()
    if kind == "pin":
        run(z, "tree", "delete", "-store", store, series)
    for k, i in (("volume", state[1]), ("tree", state[0])):
        run(z, k, "retain", "-store", store, "-keep", "1", i)
    run(z, "gc", "-store", store, "-apply")
    row["store"] = du(store)
    row["left"] = [d for d in ("views",) if os.path.exists(os.path.join(store, d))] + os.listdir(os.path.join(store, "snapshots"))
    print(json.dumps(row), flush=True)


def main():
    w, new, pin, what, rounds = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2]), os.path.abspath(sys.argv[3]), sys.argv[4], int(sys.argv[5])
    mods, size = SETS[what]
    os.makedirs(w, exist_ok=True)
    fetch(w, mods, size)
    sf = os.path.join(w, "state.json")
    if not os.path.exists(sf):
        srv = Server(pin, os.path.join(w, "base"), 9205)
        app = App(w, pin, srv)
        app.load(size)
        srv.stop()
        json.dump([app.tree, app.vol], open(sf, "w"))
    state = json.load(open(sf))
    arms = [("none-", pin), ("view-few", new), ("pin-few", pin), ("view-all", new), ("pin-all", pin)]
    for r in range(rounds):
        for i in range(len(arms)):
            name, z = arms[(i + r) % len(arms)]
            arm(w, z, name, state, 9206, r)


if __name__ == "__main__":
    main()
