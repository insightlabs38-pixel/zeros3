#!/usr/bin/env python3
"""lab.py ENGINE DATA WORK [ROUNDS]  a workspace's changes carried to an independent store and back (HOLDOUT.md). DATA is what fetch.py made.
A line of JSON per round. Commands run on stopped stores, but for the edits at home, which go through its server."""
import atexit, datetime, filecmp, hashlib, hmac, http.client, json, os, shutil, signal, socket, subprocess, sys, time, urllib.parse

for k in [k for k in os.environ if k.startswith("AWS_")]:
    del os.environ[k]
z, data, work = [os.path.abspath(x) for x in sys.argv[1:4]]
rounds = int(sys.argv[4]) if len(sys.argv) > 4 else 3
AK, SK, PORT = "AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01", 9211
EP = "http://127.0.0.1:%d" % PORT
at = lambda *n: os.path.join(work, *n)
cost = {}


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


def io_of(pid):
    try:
        return dict((k, int(v)) for k, v in (l.split(": ") for l in open("/proc/%d/io" % pid).read().splitlines()))
    except (OSError, ValueError):
        return {}


def run(name, *cmd, ok=(0,)):
    """runs a command; cost[name] has its wall time, CPU seconds, bytes given to write calls and to the disk"""
    t = time.monotonic()
    p = subprocess.Popen([z] + list(cmd), stdout=subprocess.PIPE, stderr=open(at("err"), "w"), cwd=work)
    out = p.stdout.read()
    os.waitid(os.P_PID, p.pid, os.WEXITED | os.WNOWAIT)
    wall, io = time.monotonic() - t, io_of(p.pid)
    _, status, ru = os.wait4(p.pid, 0)
    p.returncode = os.waitstatus_to_exitcode(status)
    if p.returncode not in ok:
        sys.exit("%s: %d %s" % (cmd, p.returncode, open(at("err")).read()[-2000:]))
    if name:
        cost[name] = {"s": round(wall, 3), "cpu": round(ru.ru_utime + ru.ru_stime, 2), "disk_mb": round(ru.ru_oublock * 512 / 1e6, 2), "rss_mb": ru.ru_maxrss // 1024}
        if io:
            cost[name]["read_mb"], cost[name]["written_mb"] = round(io["rchar"] / 1e6, 2), round(io["wchar"] / 1e6, 2)
    try:
        return json.loads(out)
    except ValueError:
        return out.decode().strip()


def serve(store):
    p = subprocess.Popen([z, "serve", "-store", at(store), "-addr", "127.0.0.1:%d" % PORT], stdout=subprocess.DEVNULL, stderr=open(at("serve.log"), "a"))
    atexit.register(p.kill)
    while True:
        try:
            socket.create_connection(("127.0.0.1", PORT), 1).close()
            return p
        except OSError:
            assert p.poll() is None, open(at("serve.log")).read()[-2000:]
            time.sleep(0.005)


def stop(p):
    p.send_signal(signal.SIGTERM)
    p.wait()


def equal(a, b):
    """names, bytes, modes and times of files; objects have only the first two. .zeros3 is the list that a restore of objects adds"""
    n = 0
    for d, dirs, files in os.walk(a):
        o = os.path.join(b, os.path.relpath(d, a))
        assert sorted(os.listdir(d)) == sorted(x for x in os.listdir(o) if x != ".zeros3"), (d, o)
        for f in files:
            x, y = os.path.join(d, f), os.path.join(o, f)
            assert filecmp.cmp(x, y, shallow=False), (x, y)
            s, t = os.lstat(x), os.lstat(y)
            assert (s.st_mode, s.st_mtime_ns) == (t.st_mode, t.st_mtime_ns) or "docs" in a, (x, s, t)
            n += 1
    return n


mb = lambda n: round(n / 1e6, 3)
size = lambda d: mb(int(subprocess.check_output(["du", "-sB1", d]).split()[0]))


def one(n):
    cost.clear()
    shutil.rmtree(work, ignore_errors=True)
    os.makedirs(work)
    r = {"round": n}
    # The application at home, and a copy of its first state elsewhere, by a full archive.
    s = serve("home")
    tree = run(None, "tree", "import", "-endpoint", EP, data + "/0/site")["root"]["tree"]
    vol = run(None, "image", "capture", "-endpoint", EP, data + "/0/disk.img")["volume"]
    s3 = S3()
    s3.req("PUT", "/app")
    run(None, "sync", "-endpoint", EP, data + "/0/docs", "s3://app/docs/")
    app = run(None, "capture", "create", "-endpoint", EP, "-name", "app", "site=tree:" + tree, "disk=volume:" + vol, "docs=s3://app/docs")["series"]
    run("full0", "capture", "archive", "-endpoint", EP, "-compression", "gzip", "-out", at("full0.tar"), app)
    # A workspace, and the next state in it.
    w = run("create", "workspace", "create", "-endpoint", EP, app)
    ws, m = w["series"], w["at"]
    run("edit tree", "tree", "sync", "-endpoint", EP, data + "/1/site", m["site"].split(":")[1])
    run("edit disk", "image", "capture", "-endpoint", EP, "-volume", m["disk"].split(":")[1], data + "/1/disk.img")
    run("edit docs", "sync", "-endpoint", EP, data + "/1/docs", m["docs"])
    names = lambda d: {os.path.relpath(os.path.join(p, f), d) for p, _, l in os.walk(d) for f in l}
    for k in sorted(names(data + "/0/docs") - names(data + "/1/docs")):
        s3.req("DELETE", "/" + m["docs"][5:] + k)
    run("save", "workspace", "save", "-endpoint", EP, ws)
    e = run("export online", "workspace", "export", "-endpoint", EP, "-out", at("w.tar"), ws)
    r["content_mb"], r["metadata_mb"], r["w_mb"] = mb(e["content_bytes"]), mb(e["metadata_bytes"]), mb(os.path.getsize(at("w.tar")))
    stop(s)
    for c in ("lzma", "gzip", "off"):
        run("export " + c, "workspace", "export", "-store", at("home"), "-compression", c, "-out", at("w-%s.tar" % c), ws + "@2")
        r["w_%s_mb" % c] = mb(os.path.getsize(at("w-%s.tar" % c)))
        run("full " + c, "capture", "archive", "-store", at("home"), "-compression", c, "-out", at("full-%s.tar" % c), ws)
        r["full_%s_mb" % c] = mb(os.path.getsize(at("full-%s.tar" % c)))
    run("based", "capture", "archive", "-store", at("home"), "-base", at("full0.tar"), "-out", at("based.tar"), ws)
    r["based_lzma_mb"] = mb(os.path.getsize(at("based.tar")))
    # Elsewhere: from the file to the first use, against a full archive into a new store and as files.
    run("import full0", "archive", "import", "-store", at("away"), at("full0.tar"))
    r["away_mb"] = size(at("away"))
    for c in ("lzma", "gzip"):
        shutil.copytree(at("away"), at("away-" + c))
        os.sync()
        run("import " + c, "workspace", "import", "-store", at("away-" + c), at("w-%s.tar" % c))
        r["away_%s_mb" % c] = size(at("away-" + c))
        if c == "lzma":
            shutil.copytree(at("away"), at("away-raw"))
            run("import lzma raw", "workspace", "import", "-store", at("away-raw"), "-wire-link-mbit", "0", at("w-lzma.tar"))
            r["away_raw_mb"] = size(at("away-raw"))
        run("import full " + c, "archive", "import", "-store", at("new-" + c), at("full-%s.tar" % c))
        r["new_%s_mb" % c] = size(at("new-" + c))
        run("extract " + c, "capture", "restore", "-from", at("full-%s.tar" % c), "-out", at("out-" + c), ws)
    a = at("away-lzma")
    assert run("first file", "tree", "cat", "-store", a, m["site"].split(":")[1], "RELEASE") == 1
    for name, store in ("home", at("home")), ("away", a), ("new", at("new-lzma")):
        run("read " + name, "capture", "restore", "-store", store, "-out", at("read-" + name), ws)
    r["files"] = 0
    for d in "read-home", "read-away", "read-new", "out-lzma":
        for part in "site", "docs":
            r["files"] += equal(data + "/1/" + part, at(d, part))
        assert filecmp.cmp(data + "/1/disk.img", at(d, "disk.img"), shallow=False)
    # Home again after more work elsewhere, while the application went on.
    open(at("note"), "w").write("note\n")
    subprocess.run([z, "tree", "write", "-store", a, m["site"].split(":")[1], "NOTE"], stdin=open(at("note")), stdout=subprocess.DEVNULL, check=True)
    run("export back", "workspace", "export", "-store", a, "-since", "2", "-out", at("back.tar"), ws)
    r["back_mb"] = mb(os.path.getsize(at("back.tar")))
    run("import back", "workspace", "import", "-store", at("home"), at("back.tar"))
    before = size(at("home"))
    x = run("apply", "workspace", "apply", "-store", at("home"), ws)
    assert [y["status"] for y in x["members"]] == ["taken", "taken", "taken"], x
    r["apply_adds_mb"] = round(size(at("home")) - before, 3)
    run("restore", "capture", "restore", "-store", at("home"), "-out", at("last"), app)
    os.remove(at("last", "site", "NOTE"))
    shutil.copystat(data + "/1/site", at("last", "site"))
    equal(data + "/1/site", at("last", "site"))
    assert filecmp.cmp(data + "/1/disk.img", at("last", "disk.img"), shallow=False)
    run("verify", "verify", "-store", at("home"), "-deep")
    r["cost"] = dict(cost)
    print(json.dumps(r), flush=True)


for n in range(rounds):
    one(n)
shutil.rmtree(work, ignore_errors=True)
