#!/usr/bin/env python3
"""oracle.py ZEROS3 DIR SEED SECONDS: random batches from an independent client against a server that is killed at random.

Written from docs/ZEROS3_PROTOCOL.md alone: own SigV4, own model of a file system, tarfile as the reader. Several trees; for each the
client knows the state after every answered batch. A batch whose answer was lost must have happened whole or not at all."""
import atexit, base64, copy, hashlib, hmac, http.client, io, json, os, random, signal, socket, subprocess, sys, tarfile, threading, time, urllib.parse, zlib, datetime

exe, root, seed, seconds = sys.argv[1], sys.argv[2], int(sys.argv[3]), float(sys.argv[4])
AK, SK, PORT = "testkey", "testsecret0123456789", 19000 + seed % 500
rng = random.Random(seed)
sha = lambda b: hashlib.sha256(b).hexdigest()


class Lost(Exception):
    pass


def call(method, path, query="", body=b""):
    now = datetime.datetime.now(datetime.timezone.utc).strftime("%Y%m%dT%H%M%SZ")
    host, h = "127.0.0.1:%d" % PORT, sha(body)
    q = "&".join(sorted(query.split("&"))) if query else ""
    canon = "\n".join([method, path, q, "host:" + host, "x-amz-content-sha256:" + h, "x-amz-date:" + now, "", "host;x-amz-content-sha256;x-amz-date", h])
    scope = now[:8] + "/us-east-1/s3/aws4_request"
    k = ("AWS4" + SK).encode()
    for p in scope.split("/"):
        k = hmac.new(k, p.encode(), hashlib.sha256).digest()
    sig = hmac.new(k, "\n".join(["AWS4-HMAC-SHA256", now, scope, sha(canon.encode())]).encode(), hashlib.sha256).hexdigest()
    try:
        c = http.client.HTTPConnection("127.0.0.1", PORT, timeout=60)
        c.request(method, path + ("?" + q if q else ""), body, {"Host": host, "x-amz-date": now, "x-amz-content-sha256": h, "Authorization":
                  "AWS4-HMAC-SHA256 Credential=%s/%s, SignedHeaders=host;x-amz-content-sha256;x-amz-date, Signature=%s" % (AK, scope, sig)})
        r = c.getresponse()
        return r.status, r.read()
    except (OSError, http.client.HTTPException):
        raise Lost()


class Server:
    def __init__(self):
        self.start()

    def start(self):
        try:
            socket.create_connection(("127.0.0.1", PORT)).close()
            sys.exit("port %d is in use" % PORT)
        except OSError:
            pass
        self.p = subprocess.Popen([exe, "serve", "-store", root, "-addr", "127.0.0.1:%d" % PORT, "-access-key", AK, "-secret-key", SK, "-region", "us-east-1",
                                   "-maintenance", "all", "-maintenance-interval", "100ms"], stdout=open(root + ".log", "a"), stderr=subprocess.STDOUT)
        while True:
            try:
                socket.create_connection(("127.0.0.1", PORT)).close()
                return
            except OSError:
                if self.p.poll() is not None:
                    sys.exit("the server ended: see " + root + ".log")
                time.sleep(0.01)

    def kill(self):
        self.p.send_signal(signal.SIGKILL)
        self.p.wait()


class Refused(Exception):
    pass


class Model:
    """Inodes by number; a directory maps names (bytes) to numbers."""

    def __init__(self):
        self.n, self.last = {1: dict(t="d", mode=0o755, kids={}, x={}, at=None)}, 1

    def find(self, path):
        i = 1
        for c in [c for c in path.split(b"/") if c]:
            if self.n[i]["t"] != "d" or c not in self.n[i]["kids"]:
                raise Refused()
            i = self.n[i]["kids"][c]
        return i

    def up(self, path, free=True):
        d, _, name = path.rpartition(b"/")
        d = self.find(d)
        if self.n[d]["t"] != "d" or free and name in self.n[d]["kids"]:
            raise Refused()
        return d, name

    def make(self, path, **f):
        d, name = self.up(path)
        self.last += 1
        self.n[self.last] = dict(dict(mode=0o644, x={}, at=None), **f)
        self.n[d]["kids"][name], self.n[d]["at"] = self.last, None
        return self.last

    def file(self, path, mode=0o644):
        try:
            i = self.find(path)
        except Refused:
            return self.make(path, t="f", data=b"", mode=mode)
        if self.n[i]["t"] != "f":
            raise Refused()
        return i

    def below(self, i):
        yield i
        for k in self.n[i].get("kids", {}).values():
            yield from self.below(k)

    def gc(self):
        live = set(self.below(1))
        self.n = {i: x for i, x in self.n.items() if i in live}

    def apply(self, o, data):
        p, op = o["p"], o["op"]
        to = o.get("q")
        if op == "mkdir":
            self.make(p, t="d", kids={}, mode=o["mode"])
        elif op in ("put", "write", "append"):
            i = self.file(p)
            f = self.n[i]
            off = len(f["data"]) if op == "append" else o.get("offset", 0)
            b = f["data"] + bytes(max(0, off - len(f["data"])))
            if data:
                f["data"] = b[:off] + data + b[off + len(data):]
            f["at"] = None
            if op == "put":
                size = o.get("size", off + len(data))
                f["data"] = f["data"][:size] + bytes(max(0, size - len(f["data"])))
                f["mode"], f["at"] = o["mode"], o["at"]
        elif op == "truncate":
            f = self.n[self.file(p)]
            f["data"], f["at"] = f["data"][:o["size"]] + bytes(max(0, o["size"] - len(f["data"]))), None
        elif op == "symlink":
            self.make(p, t="l", target=o["target"], mode=0o777)
        elif op == "mknod":
            self.make(p, t=o["type"], dev=o["device"], mode=o["mode"])
        elif op == "link":
            i = self.find(p)
            d, name = self.up(to)
            if self.n[i]["t"] == "d":
                raise Refused()
            self.n[d]["kids"][name], self.n[d]["at"] = i, None
        elif op == "clone":
            i = self.find(p)
            if self.n[i]["t"] != "f":
                raise Refused()
            self.make(to, **copy.deepcopy(self.n[i]))
        elif op == "remove":
            i, names = 1, p.split(b"/")
            for c in names if o["all"] else []:  # nothing there, or nothing above it, is no error
                if self.n[i]["t"] != "d":
                    raise Refused()
                if c not in self.n[i]["kids"]:
                    return
                i = self.n[i]["kids"][c]
            d, name = self.up(p, False)
            if name not in self.n[d]["kids"]:
                raise Refused()
            i = self.n[d]["kids"][name]
            if self.n[i]["t"] == "d" and self.n[i]["kids"] and not o["all"]:
                raise Refused()
            del self.n[d]["kids"][name]
            self.n[d]["at"] = None
        elif op == "rename":
            i = self.find(p)
            d0, n0 = self.up(p, False)
            d1, n1 = self.up(to, False)
            if d1 in set(self.below(i)) and self.n[i]["t"] == "d":
                raise Refused()
            j = self.n[d1]["kids"].get(n1)
            if j == i:
                return
            if j is not None and ((self.n[i]["t"] == "d") != (self.n[j]["t"] == "d") or self.n[j].get("kids")):
                raise Refused()
            del self.n[d0]["kids"][n0]
            self.n[d1]["kids"][n1] = i
            self.n[d0]["at"] = self.n[d1]["at"] = None
        elif op == "setattr":
            i = self.find(p)
            self.n[i]["mode"], self.n[i]["at"] = o["mode"], o["at"]
        elif op == "setxattr":
            self.n[self.find(p)]["x"][o["name"]] = data
        elif op == "removexattr":
            if self.n[self.find(p)]["x"].pop(o["name"], None) is None:
                raise Refused()

    def state(self):
        out, first = {}, {}

        def walk(p, i):
            x = self.n[i]
            first.setdefault(i, p)
            out[p] = (x["t"], x["mode"] if x["t"] != "l" else 0, first[i] if x["t"] != "l" else p, x.get("data"), x.get("target"), x.get("dev", 0) if x["t"] in ("c", "b") else 0, x["x"], x["at"])
            for name, k in sorted(x.get("kids", {}).items()):
                walk((p + b"/" + name).lstrip(b"/"), k)
        walk(b"", 1)
        return {p: v for p, v in out.items() if v[0] != "s"}  # tar has no sockets


NAMES = [b"a", b"b", b"c", b"dir", b"\xff\xfe", b"x y\n"]


def path():
    return b"/".join(rng.choice(NAMES) for _ in range(rng.choice([1, 1, 2, 2, 3])))


def content():
    n = rng.choice([0, 1, 2000, 2049, 30_000, 200_000, 900_000])
    return rng.choice([bytes(n), rng.randbytes(n), (b"line %d\n" % n * (n // 6 + 1))[:n]])


def batch(m):
    """Random operations as (json, data); chunks to have ready; the model afterwards, or None if some operation is refused."""
    lines, chunks, m = [], {}, copy.deepcopy(m)
    for _ in range(rng.randint(1, 12)):
        op = rng.choice(["mkdir", "mkdir", "put", "put", "put", "write", "append", "truncate", "symlink", "mknod", "link", "clone", "remove", "rename", "setattr", "setxattr", "removexattr"])
        o, data, mode, at = dict(op=op, p=path()), b"", rng.randrange(512), (rng.randrange(-10**9, 4 * 10**9), rng.randrange(10**9))
        j = {"op": op}
        if op in ("mkdir", "put", "mknod", "setattr"):
            o["mode"], j["mode"] = mode, "%o" % mode
        if op in ("put", "setattr"):
            o["at"], j["mtime"] = at, "@%d.%09d" % at
        if op in ("link", "clone", "rename"):
            o["q"] = path()
        if op == "remove":
            o["all"] = rng.random() < 0.4
            if o["all"]:
                j["all"] = True
        if op == "truncate" or op == "put" and rng.random() < 0.3:
            o["size"] = j["size"] = rng.choice([0, 100, 5000, 700_000])
        if op == "symlink":
            o["target"] = rng.choice([b"a", b"../\xff"])
            j["target_base64"] = base64.b64encode(o["target"]).decode()
        if op == "mknod":
            o["type"], j["type"] = rng.choice([("p", "fifo"), ("s", "socket"), ("c", "character device"), ("b", "block device")])
            o["device"] = j["device"] = rng.randrange(1 << 20) if o["type"] in "cb" else 0
        if op in ("setxattr", "removexattr"):
            o["name"] = j["name"] = "user." + rng.choice("abc")
        if op in ("put", "write", "append", "setxattr"):
            data = content()[:60_000 if op == "setxattr" else None]
            if op == "write":
                o["offset"] = j["offset"] = rng.choice([0, 3, 50_000, 400_000])
            if op != "setxattr" and len(data) > 3000 or op != "setxattr" and data and rng.random() < 0.2:
                j["chunks"], at0 = [], 0
                while at0 < len(data):
                    c = data[at0:at0 + rng.choice([1000, 40_000, 262_144])]
                    if not any(c):
                        j["chunks"].append({"length": len(c)})
                    else:
                        chunks[sha(c)] = c
                        j["chunks"].append({"sha256": sha(c), "length": len(c)})
                    at0 += len(c)
            else:
                j["data"] = base64.b64encode(data).decode()
        for name, key in ((o["p"], "path"), (o.get("q"), "to")):
            if name is not None:
                try:
                    j[key] = name.decode()
                except UnicodeDecodeError:
                    j[key + "_base64"] = base64.b64encode(name).decode()
        lines.append(json.dumps(j))
        if m is not None:
            try:
                m.apply(o, data)
            except Refused:
                m = None
                if rng.random() < 0.7:
                    lines.pop()  # mostly good batches: this one ends here
                    m = replay(lines_model, lines)
                    break
        lines_ops.append((o, data))
    return lines, chunks, m


lines_ops, lines_model = [], None


def replay(m, lines):
    m = copy.deepcopy(m)
    for o, d in lines_ops[:len(lines)]:
        m.apply(o, d)
    return m


def read(tree, gen):
    code, b = call("GET", "/_zeros3/v1/export", "format=tar&gen=%d&tree=%s" % (gen, tree))
    assert code == 200, b[:300]
    out, first = {}, {}
    with tarfile.open(fileobj=io.BytesIO(b), errors="surrogateescape") as t:
        for e in t:
            p = os.fsencode(e.name.rstrip("/")) if e.name.rstrip("/") != "." else b""
            x = {k[len("SCHILY.xattr."):]: v.encode("utf-8", "surrogateescape") for k, v in e.pax_headers.items() if k.startswith("SCHILY.xattr.")}
            if e.islnk():
                out[p] = out[os.fsencode(e.linkname)]
                continue
            t_ = {tarfile.DIRTYPE: "d", tarfile.SYMTYPE: "l", tarfile.FIFOTYPE: "p", tarfile.CHRTYPE: "c", tarfile.BLKTYPE: "b"}.get(e.type, "f")
            data = t.extractfile(e).read() if t_ == "f" else None
            dev = e.devmajor << 8 | e.devminor & 0xff | (e.devminor & ~0xff) << 12 if t_ in "cb" else 0
            out[p] = (t_, e.mode & 0o7777 if t_ != "l" else 0, p, data, os.fsencode(e.linkname) if t_ == "l" else None, dev, x, e.pax_headers.get("mtime", str(int(e.mtime))))
    return out


def same(want, got):
    if want.keys() != got.keys():
        return "names %r" % (want.keys() ^ got.keys())
    for p, w in want.items():
        g = got[p]
        at = w[7]
        when = None if at is None else at[0] * 10**9 + at[1]
        s = g[7] if "." in g[7] else g[7] + "."
        whole, frac = s.split(".")
        have = int(whole) * 10**9 + (-1 if whole.startswith("-") else 1) * int((frac + "0" * 9)[:9])
        xs = {k: v for k, v in w[6].items()}
        if w[:6] != g[:6] or xs != g[6] or when is not None and when != have:
            return "%r: want %r, got %r" % (p, [str(x)[:90] for x in w], [str(x)[:90] for x in g])
    return ""


def main():
    global lines_model
    srv = Server()
    atexit.register(lambda: srv.p.kill())
    stats = dict(batches=0, committed=0, refused=0, kills=0, lost=0, lost_done=0, checked=0, missing=0)
    trees = {}  # id -> [generation, model]
    passes = {}  # of maintenance, by server process: as last seen
    old = []    # (id, generation, state) to be read again at the end
    end = time.time() + seconds

    def killer():
        while time.time() < end - 2:
            time.sleep(rng2.uniform(0.02, 1.5))
            if kill_ok.is_set():
                kill_ok.clear()
                srv.kill()
                stats["kills"] += 1
    rng2, kill_ok = random.Random(seed + 1), threading.Event()
    threading.Thread(target=killer, daemon=True).start()

    def again():
        srv.p.wait()
        srv.start()

    def steady(*a):
        while True:
            try:
                return call(*a)
            except Lost:
                again()
    while time.time() < end:
        kill_ok.set()
        if len(trees) < 4 and rng.random() < 0.3 or not trees:
            t = "%08x-0000-7000-8000-%012x" % (rng.getrandbits(32), rng.getrandbits(48))
            gen, m, q = 0, Model(), "create=1&tree=" + t
        else:
            t = rng.choice(list(trees))
            (gen, m), q = trees[t], "expect=%d&tree=%s" % (trees[t][0], t)
        lines_model, lines_ops[:] = m, []
        lines, chunks, after = batch(m)
        if not lines:
            continue
        body = "\n".join(lines).encode()
        if rng.random() < 0.5:
            z = zlib.compressobj(wbits=-15)
            body, q = z.compress(body) + z.flush(), q + "&deflate=1"
        stats["batches"] += 1
        code = None
        for _ in range(8):
            try:
                code, b = call("POST", "/_zeros3/v1/tree/apply", q, body)
            except Lost:
                again()
                code = None
                break
            r = json.loads(b)
            if r.get("status") != "missing":
                break
            stats["missing"] += len(r["missing"])
            for c in r["missing"]:
                steady("PUT", "/_zeros3/v1/chunks/" + c["sha256"], "", chunks[c["sha256"]])
        if code is None:  # whole or not at all
            stats["lost"] += 1
            c, b = steady("GET", "/_zeros3/v1/tree/show", "tree=" + t)
            now = json.loads(b)["generation"] if c == 200 else 0
            if now == gen:
                continue
            assert after is not None and now == gen + 1, (gen, now, lines)
            stats["lost_done"] += 1
        elif after is None:
            assert code in (400, 404, 409), (code, b, lines)
            stats["refused"] += 1
            c, b = steady("GET", "/_zeros3/v1/tree/show", "tree=" + t)
            assert (json.loads(b)["generation"] if c == 200 else 0) == gen
            continue
        else:
            assert code == 200 and r["status"] in ("committed", "unchanged"), (code, b[:500], lines)
        after.gc()
        gen = gen + 1 if code is None or r["status"] == "committed" else gen
        trees[t] = [gen, after]
        stats["committed"] += 1
        if rng.random() < 0.4:
            kill_ok.clear()
            state = after.state()
            while True:
                try:
                    d = same(state, read(t, gen))
                    break
                except Lost:
                    again()
            assert not d, (t, gen, d, lines)
            stats["checked"] += 1
            passes[srv.p.pid] = json.loads(steady("GET", "/_zeros3/v1/maintenance")[1])["passes"]
            if len(old) < 150:
                old.append((t, gen, state))
    kill_ok.clear()
    time.sleep(0.1)
    if srv.p.poll() is not None:
        srv.start()
    for t, gen, state in old:
        d = same(state, read(t, gen))
        assert not d, ("at the end", t, gen, d)
    srv.p.terminate()
    srv.p.wait()
    r = subprocess.run([exe, "verify", "-store", root, "-deep"], capture_output=True, text=True)
    assert r.returncode == 0, r.stdout[-2000:] + r.stderr[-2000:]
    print("seed", seed, json.dumps(stats), "older generations read again:", len(old), "verify -deep clean; maintenance passes seen:", sum(passes.values()))


main()
