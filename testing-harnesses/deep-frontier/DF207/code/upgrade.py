#!/usr/bin/env python3
"""upgrade.py ENGINE DATA WORK [ROUNDS]  an application goes to its next state and back, in parts or as a group (HOLDOUT.md).
DATA is what fetch.py made. A line of JSON per arm and round."""
import atexit, datetime, filecmp, hashlib, hmac, http.client, json, os, shutil, signal, socket, struct, subprocess, sys, threading, time, urllib.parse

for k in [k for k in os.environ if k.startswith("AWS_")]:
    del os.environ[k]
z, data, work = [os.path.abspath(x) for x in sys.argv[1:4]]
rounds = int(sys.argv[4]) if len(sys.argv) > 4 else 3
AK, SK, PORT = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01", 9207
EP = "http://127.0.0.1:%d" % PORT
at = lambda *n: os.path.join(work, *n)
size = lambda d: int(subprocess.check_output(["du", "-sB1", d]).split()[0])
MARK = 256 << 20


class S3:
    """signed requests by a code of its own"""

    def __init__(s):
        s.c = http.client.HTTPConnection("127.0.0.1", PORT)

    def req(s, m, path, q="", body=b""):
        d = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
        h = {"host": "127.0.0.1:%d" % PORT, "x-amz-date": d, "x-amz-content-sha256": hashlib.sha256(body).hexdigest()}
        p = urllib.parse.quote(path)
        can = "\n".join([m, p, q, "".join("%s:%s\n" % (k, h[k]) for k in sorted(h)), ";".join(sorted(h)), h["x-amz-content-sha256"]])
        sc = d[:8] + "/us-east-1/s3/aws4_request"
        k = ("AWS4" + SK).encode()
        for x in (d[:8], "us-east-1", "s3", "aws4_request"):
            k = hmac.new(k, x.encode(), hashlib.sha256).digest()
        sig = hmac.new(k, "\n".join(["AWS4-HMAC-SHA256", d, sc, hashlib.sha256(can.encode()).hexdigest()]).encode(), hashlib.sha256).hexdigest()
        h["authorization"] = "AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=%s, Signature=%s" % (AK, sc, ";".join(sorted(k for k in h if k != "authorization")), sig)
        s.c.request(m, p + ("?" + q if q else ""), body, h)
        r = s.c.getresponse()
        b = r.read()
        assert r.status < 300, (m, path, r.status, b[:500])
        return b


def run(*cmd, raw=False):
    p = subprocess.run([z] + list(cmd), capture_output=True, cwd=work)
    if p.returncode:
        sys.exit("%s: %s %s" % (cmd, p.stdout[-2000:], p.stderr[-2000:]))
    if raw:
        return p.stdout.decode().strip()
    return json.loads(p.stdout)


def online(*cmd, raw=False):
    n = 2 if cmd[0] in ("volume", "tree", "image", "capture", "stage", "view", "transaction") else 1
    return run(*cmd[:n], "-endpoint", EP, *cmd[n:], raw=raw)


def serve():
    try:
        socket.create_connection(("127.0.0.1", PORT), 1).close()
        sys.exit("port %d is taken" % PORT)
    except OSError:
        pass
    p = subprocess.Popen([z, "serve", "-store", at("store"), "-addr", "127.0.0.1:%d" % PORT], stdout=subprocess.DEVNULL, stderr=open(at("serve.log"), "a"))
    atexit.register(p.kill)
    while True:
        try:
            socket.create_connection(("127.0.0.1", PORT), 1).close()
            return p
        except OSError:
            assert p.poll() is None, open(at("serve.log")).read()[-2000:]
            time.sleep(0.002)


def sent():
    """bytes the loopback interface carried"""
    return int([l for l in open("/proc/net/dev") if l.strip().startswith("lo:")][0].split()[1])


class Looks(threading.Thread):
    """asks for the marks of all parts, by one view each, until told to stop"""

    def __init__(s, members):
        threading.Thread.__init__(s)
        s.m, s.l, s.end, s.bytes = members, [], False, 0

    def run(s):
        c, n = S3(), 0
        while not s.end:
            n += 1
            t0 = time.time()
            v = json.loads(c.req("POST", "/_zeros3/v1/view", "", json.dumps(dict(VIEW, view="%08x-0000-4000-8000-%012x" % (os.getpid(), n * 1000 + s.name.__hash__() % 1000), members=s.m)).encode()))
            b = c.req("POST", "/_zeros3/v1/view/read", "view=" + v["view"], json.dumps({"reads": [{"path": "docs/RELEASE", "length": 1}, {"path": "site/RELEASE", "length": 1}, {"path": "disk.img", "offset": MARK, "length": 1}]}).encode())
            c.req("DELETE", "/_zeros3/v1/view", "view=" + v["view"])
            s.l.append((t0, time.time(), b[4 + struct.unpack(">I", b[:4])[0]:].decode()))

    def done(s):
        s.end = True
        s.join()
        mixed = [x for x in s.l if len(set(x[2])) > 1]
        return dict(looks=len(s.l), mixed=len(mixed), mixed_s=round(mixed[-1][1] - mixed[0][0], 3) if mixed else 0, last=s.l[-1][2])


VIEW = {"version": 1, "ttl_seconds": 60}


def tree(dir):
    out = {}
    for d, _, fs in os.walk(dir):
        for f in fs:
            out[os.path.relpath(os.path.join(d, f), dir)] = hashlib.sha256(open(os.path.join(d, f), "rb").read()).hexdigest()
    return out


def equal(dir, n):
    """a restored capture against the files of state n"""
    want = at0("%d" % n)
    os.path.exists(dir + "/docs/.zeros3") and shutil.rmtree(dir + "/docs/.zeros3")  # the export's own list of ETags
    assert tree(dir + "/docs") == tree(want + "/docs") and tree(dir + "/site") == tree(want + "/site")
    assert filecmp.cmp(dir + "/disk.img", want + "/disk.img", shallow=False)


at0 = lambda n: os.path.join(data, n)


def parts(n, ids, s3):
    """the changes one after the other"""
    src = at0(str(n))
    online("sync", src + "/docs", "s3://shop/docs", raw=True)
    have = {x[len("docs/"):] for x in listing(s3)}
    for k in sorted(have - set(tree(src + "/docs"))):
        s3.req("DELETE", "/shop/docs/" + k)
    online("tree", "sync", src + "/site", ids["site"])
    if "disk0" in ids:  # back: the server has the old generation, and `image capture` would find it and do nothing
        online("compose", "volume:%s@%d" % (ids["disk"], ids["disk%d" % n]), "volume:" + ids["disk"], raw=True)
    else:
        online("image", "capture", "-volume", ids["disk"], src + "/disk.img", raw=True)


def listing(s3):
    out, tok = [], ""
    while True:
        b = s3.req("GET", "/shop", "&".join((["continuation-token=" + urllib.parse.quote(tok, safe="")] if tok else []) + ["list-type=2", "prefix=docs%2F"])).decode()
        import re, html
        out += [html.unescape(x) for x in re.findall("<Key>(.*?)</Key>", b)]
        m = re.search("<NextContinuationToken>(.*?)</", b)
        if not m:
            return out
        tok = html.unescape(m.group(1))


def group(n, ids, t):
    """the same through a stage"""
    src = at0(str(n))
    st = online("stage", "create", "s3://shop/docs", raw=True).split()[0]
    online("stage", "put", "-mirror", st, src + "/docs", "s3://shop/docs", raw=True)
    site = online("stage", "tree", st, ids["site"], raw=True).split()[0]
    online("tree", "sync", src + "/site", site)
    disk = online("stage", "volume", st, ids["disk"], raw=True).split()[0]
    online("image", "capture", "-volume", disk, src + "/disk.img", raw=True)
    t["staged_store"] = size(at("store"))
    t0 = time.time()
    online("stage", "commit", st, raw=True)
    t["commit_s"] = round(time.time() - t0, 4)


def one(arm, r):
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    p = serve()
    s3 = S3()
    s3.req("PUT", "/shop")
    ids = {"site": online("tree", "import", at0("0/site"))["root"]["tree"]}
    online("sync", at0("0/docs"), "s3://shop/docs", raw=True)
    ids["disk"] = online("image", "capture", at0("0/disk.img"))["volume"]
    series = online("capture", "create", "-name", "shop", "docs=s3://shop/docs", "site=tree:" + ids["site"], "disk=volume:" + ids["disk"])["series"]
    out = dict(arm=arm, round=r, store0=size(at("store")))
    members = [{"name": "docs", "kind": "snapshot", "bucket": "shop", "prefix": "docs"}, {"name": "site", "kind": "tree", "id": ids["site"]}, {"name": "disk", "kind": "volume", "id": ids["disk"]}]

    looks, b0, t0 = Looks(members), sent(), time.time()
    looks.start()
    if arm == "group":
        group(1, ids, out)
    else:
        parts(1, ids, s3)
    out["forward_s"] = round(time.time() - t0, 3)
    time.sleep(0.05)
    out["forward"] = looks.done()
    assert out["forward"]["last"] == "111", out
    out["store1"] = size(at("store"))
    c = online("capture", "take", series)
    for n, r2 in ((0, online("capture", "show", series + "@1")), (1, c)):
        ids["disk%d" % n] = [m["generation"] for m in r2["members"] if m["name"] == "disk"][0]
    t0 = time.time()
    d = online("capture", "diff", series + "@1", series + "@2")
    out["diff_s"], out["needs"] = round(time.time() - t0, 3), d["needs_bytes"]

    looks, b0, t0 = Looks(members), sent(), time.time()
    looks.start()
    if arm == "group":
        x = online("capture", "revert", series + "@1")
        out["reverted"] = {k: x[k] for k in ("written", "removed", "generations")}
    else:
        parts(0, ids, s3)
    out["back_s"] = round(time.time() - t0, 3)
    time.sleep(0.05)
    out["back"] = looks.done()
    assert out["back"]["last"] == "000", out
    out["store2"] = size(at("store"))
    if arm != "group":
        online("capture", "take", series)
    # Independent copies: archives of both states, restored after the store is gone.
    for g in (2, 3):
        online("capture", "archive", "-out", at("%d.tar" % g), "-compression", "gzip", "%s@%d" % (series, g), raw=True)
    b0 = sent()
    if arm == "group":  # bytes for one way back, without readers
        online("capture", "revert", series + "@2")
        online("capture", "revert", series + "@1")
        out["back_sent"] = (sent() - b0) // 2
    else:
        parts(1, ids, s3)
        parts(0, ids, s3)
        out["back_sent"] = (sent() - b0) // 2
    p.send_signal(signal.SIGTERM)
    assert p.wait() == 0
    v = subprocess.run([z, "verify", "-store", at("store"), "-deep"], capture_output=True)
    assert v.returncode == 0, v.stdout[-2000:] + v.stderr[-2000:]
    shutil.rmtree(at("store"))
    for g, n in ((2, 1), (3, 0)):
        run("capture", "restore", "-from", at("%d.tar" % g), "-out", at("out%d" % g), "%s@%d" % (series, g))
        equal(at("out%d" % g), n)
    out["restored"] = "equal"
    print(json.dumps(out), flush=True)


for r in range(rounds):
    for arm in ("parts", "group") if r % 2 == 0 else ("group", "parts"):
        one(arm, r)
