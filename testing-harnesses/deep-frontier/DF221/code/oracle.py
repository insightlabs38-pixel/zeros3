#!/usr/bin/env python3
"""DF221 independent client and checker, written from the REAPI .proto and Bazel's HTTP cache description, not from
the Go code. Run with python3 -I.

  oracle.py protocol URL NAME      scenarios against one cache (zeros3 actions serve, bazel-remote): one JSON line each
  oracle.py storm URL SEED N       N actions from 8 threads, repeated and conflicting; checks that every hit is whole
  oracle.py layout DIR             an exported generation: every cas/xx/H has digest H, every ac/xx/K names only blobs
                                   that are there in their size (through trees)
"""
import hashlib, http.client, json, os, random, sys, threading, urllib.parse


# ---- protocol buffers (encoding and a reader of the fields that name blobs) ----

def varint(n):
    out = bytearray()
    while True:
        b = n & 0x7F
        n >>= 7
        if n:
            out.append(b | 0x80)
        else:
            out.append(b)
            return bytes(out)


def field(num, data):
    return varint(num << 3 | 2) + varint(len(data)) + data


def vfield(num, v):
    return varint(num << 3) + varint(v)


def digest(b):
    return field(1, hashlib.sha256(b).hexdigest().encode()) + vfield(2, len(b))


def directory(files, dirs=()):
    out = b""
    for name, b in sorted(files):
        out += field(1, field(1, name.encode()) + field(2, digest(b)))
    for name, d in sorted(dirs):
        out += field(2, field(1, name.encode()) + field(2, digest(d)))
    return out


def tree(root, children=()):
    return field(1, root) + b"".join(field(2, c) for c in children)


def result(files=(), dirs=(), stdout=None, exit_code=0, worker=None):
    out = b""
    for path, b in files:
        out += field(2, field(1, path.encode()) + field(2, digest(b)))
    for path, t in dirs:
        out += field(3, field(1, path.encode()) + field(3, digest(t)))
    if exit_code:
        out += vfield(4, exit_code)
    if stdout is not None:
        out += field(6, digest(stdout))
    if worker:
        out += field(9, field(1, worker.encode()))
    return out


def fields(b):
    i = 0
    while i < len(b):
        key, i = readvar(b, i)
        num, typ = key >> 3, key & 7
        if typ == 0:
            v, i = readvar(b, i)
            yield num, typ, v
        elif typ == 2:
            n, i = readvar(b, i)
            if i + n > len(b):
                raise ValueError("cut short")
            yield num, typ, b[i:i + n]
            i += n
        elif typ == 1:
            yield num, typ, b[i:i + 8]
            i += 8
        elif typ == 5:
            yield num, typ, b[i:i + 4]
            i += 4
        else:
            raise ValueError("wire type")


def readvar(b, i):
    n = s = 0
    while True:
        if i >= len(b):
            raise ValueError("varint")
        c = b[i]
        i += 1
        n |= (c & 0x7F) << s
        s += 7
        if not c & 0x80:
            return n, i


def parse_digest(b):
    h, n = "", 0
    for num, typ, v in fields(b):
        if num == 1:
            h = v.decode()
        elif num == 2:
            n = v
    return h, n


def named(res, read):
    """The (hash, size) pairs a result needs, given read(hash, size) -> bytes or None for trees."""
    need, todo = set(), []
    for num, typ, v in fields(res):
        if num == 2 and typ == 2:
            for n2, t2, v2 in fields(v):
                if n2 == 2:
                    need.add(parse_digest(v2))
        elif num in (6, 8) and typ == 2:
            need.add(parse_digest(v))
        elif num == 3 and typ == 2:
            for n2, t2, v2 in fields(v):
                if n2 == 3:
                    todo.append(parse_digest(v2))
    for d in todo:
        need.add(d)
        t = read(*d)
        if t is None:
            continue
        for n2, t2, v2 in fields(t):
            if n2 in (1, 2):
                for n3, t3, v3 in fields(v2):
                    if n3 == 1:  # FileNode
                        for n4, t4, v4 in fields(v3):
                            if n4 == 2:
                                need.add(parse_digest(v4))
    return {d for d in need if d[1] > 0}


# ---- HTTP ----

class Cache:
    def __init__(self, url):
        u = urllib.parse.urlsplit(url)
        self.host, self.base = u.netloc, u.path.rstrip("/")
        self.local = threading.local()

    def do(self, method, kind, h, body=None):
        c = getattr(self.local, "c", None)
        for attempt in range(2):
            if c is None:
                c = self.local.c = http.client.HTTPConnection(self.host, timeout=60)
            try:
                c.request(method, f"{self.base}/{kind}/{h}", body=body, headers={"Content-Length": str(len(body))} if body is not None else {})
                r = c.getresponse()
                return r.status, r.read()
            except (http.client.HTTPException, OSError):
                c.close()
                c = self.local.c = None
                if attempt:
                    raise

    def put(self, b):
        return self.do("PUT", "cas", hashlib.sha256(b).hexdigest(), b)[0]


def protocol(url, name):
    c, rng = Cache(url), random.Random(221)
    out = []

    def note(scenario, **kv):
        out.append({"cache": name, "scenario": scenario, **kv})

    a, b, big, sout = rng.randbytes(200_000), rng.randbytes(9000), rng.randbytes(48 << 20), b"warning: none\n"
    key = hashlib.sha256(b"oracle action 1").hexdigest()
    r1 = result([("out/a.o", a), ("out/b.o", b)], stdout=sout, worker="w1")
    st, _ = c.do("PUT", "ac", key, r1)
    note("result before its blobs", put=st, get=c.do("GET", "ac", key)[0])
    note("blob under a wrong digest", put=c.do("PUT", "cas", hashlib.sha256(b"x").hexdigest(), a)[0])
    note("puts of blobs", status=[c.put(x) for x in (a, b, big, sout)])
    st, _ = c.do("PUT", "ac", key, r1)
    s2, got = c.do("GET", "ac", key)
    note("result after its blobs", put=st, get=s2, exact=got == r1)
    note("repeated puts", status=[c.put(a), c.do("PUT", "ac", key, r1)[0]], exact=c.do("GET", "ac", key)[1] == r1)
    r1w = result([("out/a.o", a), ("out/b.o", b)], stdout=sout, worker="w2")
    st = c.do("PUT", "ac", key, r1w)[0]
    got = c.do("GET", "ac", key)[1]
    note("same outputs, other metadata", put=st, served="first" if got == r1 else "second" if got == r1w else "other")
    r2 = result([("out/a.o", b), ("out/b.o", a)], stdout=sout, worker="w3")
    st = c.do("PUT", "ac", key, r2)[0]
    got = c.do("GET", "ac", key)[1]
    note("conflicting outputs", put=st, served="first" if got == r1 else "second" if got == r2 else "other")
    for x, label in ((big, "48 MiB blob"), (a, "200 KB blob"), (b"", "empty blob")):
        h = hashlib.sha256(x).hexdigest()
        s, g = c.do("GET", "cas", h)
        note(label, get=s, exact=g == x, head=c.do("HEAD", "cas", h)[0])
    # A tree whose file is missing, then present.
    f1, f2 = rng.randbytes(5000), rng.randbytes(7000)
    sub = directory([("f2", f2)])
    t = tree(directory([("f1", f1)], [("sub", sub)]), [sub])
    c.put(t)
    c.put(f1)
    k2 = hashlib.sha256(b"oracle action 2").hexdigest()
    r3 = result([("o", a)], dirs=[("out/d", t)])
    st = c.do("PUT", "ac", k2, r3)[0]
    note("tree that lacks a file", put=st, get=c.do("GET", "ac", k2)[0])
    c.put(f2)
    st = c.do("PUT", "ac", k2, r3)[0]
    note("tree whole", put=st, get=c.do("GET", "ac", k2)[0])
    for x in out:
        print(json.dumps(x))


def storm(url, seed, n):
    c, base = Cache(url), random.Random(seed)
    outs = {i: base.randbytes(1000 + base.randrange(150_000)) for i in range(n)}
    errors, lock, counts = [], threading.Lock(), {"put": 0, "hit": 0, "miss": 0}

    def work(w):
        rng = random.Random(seed * 100 + w)
        for _ in range(n):
            i = rng.randrange(n)
            key = hashlib.sha256(b"storm %d" % i).hexdigest()
            if rng.random() < 0.5:
                files = [("o", outs[i]), ("p", outs[(i + 1) % n])]
                if rng.random() < 0.1:
                    files = [("o", outs[(i + 2) % n])]  # a conflicting result
                for _, x in files:
                    c.put(x)
                st = c.do("PUT", "ac", key, result(files, worker=f"w{w}"))[0]
                with lock:
                    counts["put"] += 1
                if st != 200:
                    errors.append(f"put {i}: {st}")
            else:
                st, res = c.do("GET", "ac", key)
                if st == 404:
                    with lock:
                        counts["miss"] += 1
                    continue
                with lock:
                    counts["hit"] += 1
                for h, size in named(res, lambda h, s: None):
                    s2, body = c.do("GET", "cas", h)
                    if s2 != 200 or len(body) != size or hashlib.sha256(body).hexdigest() != h:
                        errors.append(f"hit {i} names {h[:12]} which reads {s2}, {len(body)} bytes")

    ts = [threading.Thread(target=work, args=(w,)) for w in range(8)]
    for t in ts:
        t.start()
    for t in ts:
        t.join()
    print(json.dumps({"storm": url, "seed": seed, "actions": n, **counts, "errors": errors[:10], "error_count": len(errors)}))
    return not errors


def layout(d):
    have, bad = {}, []
    for root, _, files in os.walk(os.path.join(d, "cas")):
        for x in files:
            p = os.path.join(root, x)
            data = open(p, "rb").read()
            h = hashlib.sha256(data).hexdigest()
            if h != x or os.path.basename(root) != x[:2]:
                bad.append(os.path.relpath(p, d))
            have[x] = len(data)
    results = broken = 0
    for root, _, files in os.walk(os.path.join(d, "ac")):
        for x in files:
            results += 1
            res = open(os.path.join(root, x), "rb").read()

            def read(h, size):
                p = os.path.join(d, "cas", h[:2], h)
                return open(p, "rb").read() if have.get(h) == size else None
            try:
                need = named(res, read)
            except ValueError:
                bad.append(x)
                continue
            if any(have.get(h) != size for h, size in need):
                broken += 1
    print(json.dumps({"layout": d, "blobs": len(have), "blob_bytes": sum(have.values()), "results": results, "incomplete": broken, "bad": bad[:10]}))
    return not bad and not broken


if __name__ == "__main__":
    cmd = sys.argv[1]
    if cmd == "protocol":
        protocol(sys.argv[2], sys.argv[3])
    elif cmd == "storm":
        sys.exit(0 if storm(sys.argv[2], int(sys.argv[3]), int(sys.argv[4])) else 1)
    elif cmd == "layout":
        sys.exit(0 if layout(sys.argv[2]) else 1)
