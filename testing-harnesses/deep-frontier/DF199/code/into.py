#!/usr/bin/env python3
"""into.py SRC WORK  what a server's objects cost on their way into a tree or a volume of the same server.
SRC/<name>/<nn-version>/... as fetch.py of DF187 leaves it (wheels unpacked by this script). WORK gets stores; Z and PIN name the engines, ROUNDS (3).
Prints a line of JSON per round and arm. Every result is compared with the source files."""
import atexit, hashlib, json, os, random, shutil, signal, socket, subprocess, sys, time, zipfile

for k in [k for k in os.environ if k.startswith("AWS_")]:
    del os.environ[k]
src, work = os.path.abspath(sys.argv[1]), os.path.abspath(sys.argv[2])
z, pin, rounds = os.environ["Z"], os.environ["PIN"], int(os.environ.get("ROUNDS", 3))
at = lambda *n: os.path.join(work, *n)
os.makedirs(work, exist_ok=True)
port = [21000]


def run(*cmd, inp=None):
    p = subprocess.run(cmd, input=inp, stdout=subprocess.PIPE, stderr=subprocess.PIPE)
    if p.returncode:
        sys.exit("%s: %s" % (" ".join(cmd), (p.stdout + p.stderr).decode()[-1500:]))
    return p.stdout.decode()


def lo():
    for l in open("/proc/net/dev"):
        if l.strip().startswith("lo:"):
            return int(l.split(":")[1].split()[0])


size = lambda d: int(subprocess.check_output(["du", "-sB1", d]).split()[0])


class Server:
    def __init__(self, exe, store):
        port[0] += 1
        self.ep = "http://127.0.0.1:%d" % port[0]
        self.p = subprocess.Popen([exe, "serve", "-store", store, "-addr", "127.0.0.1:%d" % port[0]], stdout=subprocess.DEVNULL, stderr=open(at("serve.log"), "a"))
        atexit.register(self.p.kill)
        while True:
            try:
                socket.create_connection(("127.0.0.1", port[0]), 1).close()
                return
            except OSError:
                assert self.p.poll() is None, open(at("serve.log")).read()[-2000:]
                time.sleep(0.002)

    def cpu(self):
        f = open("/proc/%d/stat" % self.p.pid).read().rsplit(")", 1)[1].split()
        return (int(f[11]) + int(f[12])) / os.sysconf("SC_CLK_TCK")

    def stop(self):
        self.p.send_signal(signal.SIGTERM)
        assert self.p.wait() == 0


def files(d):
    out = {}
    for r, _, fs in os.walk(d):
        for f in fs:
            p = os.path.join(r, f)
            out[os.path.relpath(p, d)] = hashlib.sha256(open(p, "rb").read()).hexdigest()
    return out


def rm(p):
    shutil.rmtree(p, ignore_errors=True)
    if os.path.exists(p):
        os.remove(p)


# the arms: each gets a running server (it may stop and start it), and returns the ID of what it made
def tree_compose(s, store, _):
    return s, json.loads(run(z, "compose", "-endpoint", s.ep, "s3://b/cur/", "tree:new"))["tree"]


def tree_transfer(s, store, _):  # online on the pin: out as files, into a store of the client, and over as a generation
    snap = json.loads(run(pin, "snapshot", "create", "-json", "-endpoint", s.ep, "s3://b/cur"))["snapshot_id"]
    run(pin, "snapshot", "export", "-endpoint", s.ep, "-prefix", "cur", "-out", at("exp"), snap)
    shutil.rmtree(at("exp", ".zeros3"))
    id = json.loads(run(pin, "tree", "import", "-store", at("mine"), at("exp")))["root"]["tree"]
    m = Server(pin, at("mine"))
    run(pin, "transfer", "-from", m.ep, "-to", s.ep, "-tree", id)
    m.stop()
    return s, id


def tree_offline(s, store, down):  # the same with the server stopped for the import
    snap = json.loads(run(pin, "snapshot", "create", "-json", "-endpoint", s.ep, "s3://b/cur"))["snapshot_id"]
    run(pin, "snapshot", "export", "-endpoint", s.ep, "-prefix", "cur", "-out", at("exp"), snap)
    shutil.rmtree(at("exp", ".zeros3"))
    t = time.time()
    s.stop()
    id = json.loads(run(pin, "tree", "import", "-store", store, at("exp")))["root"]["tree"]
    s = Server(pin, store)
    down.append(time.time() - t)
    return s, id


def vol_compose(s, store, _):
    return s, json.loads(run(z, "compose", "-endpoint", s.ep, "s3://b/image", "volume:new"))["volume"]


def vol_write(s, store, _):  # download, then the volume API
    get(s, "image", at("img"))
    id = json.loads(run(pin, "volume", "create", "-endpoint", s.ep, "-size", str(os.path.getsize(at("img")))))["volume"]
    with open(at("img"), "rb") as f:
        p = subprocess.run([pin, "volume", "write", "-endpoint", s.ep, "-offset", "0", id], stdin=f, capture_output=True)
        assert p.returncode == 0, p.stderr
    return s, id


def vol_offline(s, store, down):
    t = time.time()
    s.stop()
    id = json.loads(run(pin, "volume", "import-object", "-store", store, "-bucket", "b", "-key", "image"))["volume"]
    s = Server(pin, store)
    down.append(time.time() - t)
    return s, id


def get(s, key, out, method="GET"):  # GetObject, or CreateBucket, with SigV4
    import datetime, hmac, urllib.request
    now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    host, path = s.ep[7:], "/b/" + key if key else "/b"
    empty = hashlib.sha256(b"").hexdigest()
    canon = method + "\n%s\n\nhost:%s\nx-amz-content-sha256:%s\nx-amz-date:%s\n\nhost;x-amz-content-sha256;x-amz-date\n%s" % (path, host, empty, now, empty)
    scope = now[:8] + "/us-east-1/s3/aws4_request"
    k = b"AWS4zeros3exampleSecretKeyForM1TestingOnly01"
    for x in scope.split("/"):
        k = hmac.new(k, x.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, ("AWS4-HMAC-SHA256\n%s\n%s\n%s" % (now, scope, hashlib.sha256(canon.encode()).hexdigest())).encode(), hashlib.sha256).hexdigest()
    r = urllib.request.Request(s.ep + path, method=method, headers={"x-amz-date": now, "x-amz-content-sha256": empty,
        "Authorization": "AWS4-HMAC-SHA256 Credential=AKIAZEROS3EXAMPLE01/%s, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=%s" % (scope, sig)})
    with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(r) as f, open(out, "wb") as g:
        shutil.copyfileobj(f, g, 1 << 20)


arms = {"tree": [tree_compose, tree_transfer, tree_offline], "volume": [vol_compose, vol_write, vol_offline]}

for name in sorted(os.listdir(src)):
    vers = sorted(os.listdir(os.path.join(src, name)))
    for v in vers:  # wheels become directories
        d = os.path.join(src, name, v)
        for w in [f for f in os.listdir(d) if f.endswith(".whl")]:
            zipfile.ZipFile(os.path.join(d, w)).extractall(d)
            os.remove(os.path.join(d, w))
    cur = os.path.join(src, name, vers[-1])
    want = files(cur)
    base = at(name + "-base")
    rm(base)
    img = at(name + ".img")
    rm(img)
    total = sum(os.path.getsize(os.path.join(cur, f)) for f in want)
    run("truncate", "-s", str((total * 3 // 2 + (64 << 20)) & ~0xFFFFF), img)
    run("mkfs.ext4", "-q", "-d", cur, img)
    s = Server(pin, base)
    get(s, "", "/dev/null", "PUT")
    run(pin, "sync", "-endpoint", s.ep, cur, "s3://b/cur/")
    run(pin, "sync", "-endpoint", s.ep, img, "s3://b/image")
    s.stop()
    b0 = size(base)
    for r in range(rounds):
        for kind, l in arms.items():
            l = l[:]
            random.Random(199 + r).shuffle(l)
            for arm in l:
                store = at("store")
                for p in ("store", "exp", "mine", "img"):
                    rm(at(p))
                run("cp", "-r", base, store)
                subprocess.run(["sync"])
                s = Server(z if arm.__name__.endswith("compose") else pin, store)
                down, n0, c0, t0 = [], lo(), s.cpu(), time.time()
                s0 = s
                s, id = arm(s, store, down)
                wall, sent = time.time() - t0, lo() - n0
                cpu = s.cpu() - (c0 if s is s0 else 0)
                s.stop()
                run(pin, "verify", "-store", store)
                out = at("out")
                rm(out)
                if kind == "tree":  # the pin's engine reads the result
                    run(pin, "tree", "export", "-store", store, "-out", out, id)
                    assert files(out) == want
                else:
                    run(pin, "volume", "export", "-store", store, "-out", out, id)
                    run("cmp", out, img)
                rm(out)
                print(json.dumps(dict(set=name, files=len(want), bytes=total, image=os.path.getsize(img), kind=kind, arm=arm.__name__, round=r, wall_ms=round(wall * 1e3),
                    moved=sent, server_cpu_ms=round(cpu * 1e3) if s is s0 else None, stopped_ms=round(down[0] * 1e3) if down else 0, grew=size(store) - b0)), flush=True)
