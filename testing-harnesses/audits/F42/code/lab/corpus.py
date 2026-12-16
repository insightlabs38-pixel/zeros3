#!/usr/bin/env python3
"""F42 corpus builder: deterministic generated objects plus negatives.

usage: corpus.py <outdir> <split: dev|held> <corpus_seed> <heldgen binary>

Objects are written as o_NNN.bin under shuffled indices; truth.json (family, class,
recipe, hints) is written beside them and is never read by the recognizers. Names carry
no recipe identity. Parameters are drawn from random.Random(corpus_seed) so a split is
reproducible except the negatives that are opaque by construction (os.urandom, AES key).
"""
import base64, gzip, hashlib, json, lzma, os, random, struct, subprocess, sys
import numpy as np

out, split, cseed, heldgen = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
R = random.Random(cseed)
ENG = "/home/user/f42/eng"
os.makedirs(out, exist_ok=True)
objs = []

def b64(b): return base64.b64encode(b).decode()

def seed_bytes(n):
    n = abs(n); b = b""
    while n: b += bytes([n & 0xFF]); n >>= 8
    while len(b) % 4: b += b"\0"
    return b if b else b"\0\0\0\0"

def add(data, family, cls, recipe=None, hint=None, lane3=None, note=""):
    # lane3: True when the bytes are a procedural structure lane 3 is meant to accept
    objs.append(dict(data=data, family=family, cls=cls, recipe=recipe, hint=hint,
                     lane3=bool(lane3), note=note))

SIZES = [4096, 65536, 1 << 20, 8 << 20]
def size(): return R.choice(SIZES) - R.choice([0, 0, 1, 3, 7, 13])

# ---- full-producer generator families (catalog) -----------------------------------
def py_mt(excerpt):
    seed = R.choice([R.randrange(1 << 16), R.randrange(1 << 40), R.randrange(1 << 80)])
    n = size()
    r = random.Random(seed)
    if excerpt:   # unknown alignment: a slice of a longer stream
        a = R.randrange(0, 1 << 20)
        buf = r.randbytes(((a + n + 3) // 4) * 4)
        data, off, fl = buf[a:a + n], a, 0
    else:         # straight producer calls: optional earlier call, then randbytes(n)
        skip = R.choice([0, 0, 4 << 20, 4096])
        if skip: r.randbytes(skip)
        data, off, fl = r.randbytes(n), skip, (2 if n % 4 else 0)
    add(data, "py-mt-randbytes", "pos",
        dict(Op=20, Flags=fl, Size=n, Off=off, Seed=b64(seed_bytes(seed))), hint=seed)

def np_pcg(excerpt):
    seed = R.randrange(1 << 32); n = size()
    g = np.random.Generator(np.random.PCG64(seed))
    st = g.bit_generator.state["state"]
    a = R.randrange(0, 1 << 20) if excerpt else 0
    data = g.bytes(a + n)[a:]
    s, inc = st["state"], st["inc"]
    add(data, "np-pcg64", "pos", dict(Op=19, Size=n, Off=a, Hi=s >> 64, Lo=s & (2**64 - 1),
        IHi=inc >> 64, ILo=inc & (2**64 - 1)), hint=seed)

def np_philox(excerpt):
    key = R.randrange(1 << 64); n = size()
    g = np.random.Generator(np.random.Philox(key=key))
    st = g.bit_generator.state["state"]
    a = R.randrange(0, 1 << 20) if excerpt else 0
    data = g.bytes(a + n)[a:]
    add(data, "np-philox", "pos", dict(Op=17, Size=n, Off=a, Key=[int(st["key"][0]), int(st["key"][1])],
        Ctr=[int(x) for x in st["counter"]]), hint=key)

def splitmix(excerpt):
    seed = R.randrange(1 << 64); n = size()
    a = R.randrange(0, 1 << 16) if excerpt else 0
    words = (a + n + 7) // 8
    M = 2**64 - 1; z = seed; out = bytearray()
    for _ in range(words):   # independent (Python) SplitMix64 implementation
        z = (z + 0x9E3779B97F4A7C15) & M
        x = z; x = ((x ^ (x >> 30)) * 0xBF58476D1CE4E5B9) & M
        x = ((x ^ (x >> 27)) * 0x94D049BB133111EB) & M
        out += struct.pack("<Q", x ^ (x >> 31))
    add(bytes(out[a:a + n]), "splitmix64", "pos", dict(Op=18, Size=n, Off=a, Start=seed), hint=seed)

# ---- procedural structures (lane 3 targets) ----------------------------------------
def const():
    b = R.choice([0, 0, 255, R.randrange(256)]); n = size()
    add(bytes([b]) * n, "const", "pos", dict(Op=1, Size=n, B=b), lane3=True)

def periodic():
    p = R.choice([3, 16, 100, 512, 4000]); n = size()
    pat = bytes(R.randrange(256) for _ in range(p)); ph = R.randrange(p)
    data = (pat * ((n + ph) // p + 1))[ph:ph + n]
    add(data, "periodic", "pos", dict(Op=2, Size=n, Off=ph, Pat=b64(pat)), lane3=True)

def iramp():
    w = R.choice([1, 2, 4, 8]); be = R.random() < 0.3
    dt = {1: "u1", 2: "u2", 4: "u4", 8: "u8"}[w]
    n = size() // w * w; k = n // w + 1
    start = R.randrange(1 << (8 * w - 2)) if w > 1 else R.randrange(256)
    step = R.choice([1, 1, 2, 3, 7, 1000]) if w > 1 else 1
    v = (np.arange(k, dtype=np.uint64) * np.uint64(step) + np.uint64(start)) & np.uint64((1 << (8 * w)) - 1 if w < 8 else 2**64 - 1)
    buf = v.astype((">" if be else "<") + dt).tobytes()
    ph = R.randrange(w) if R.random() < 0.3 else 0
    data = buf[ph:ph + n]
    add(data, f"iramp{w}{'be' if be else 'le'}", "pos",
        dict(Op=3, Flags=1 if be else 0, Size=len(data), Off=ph, Width=w, Start=start, Step=step), lane3=True)

def framp():
    w = R.choice([4, 8]); dt = np.float32 if w == 4 else np.float64
    start = R.choice([0.0, 1.5, -3.25, 100.0]); step = R.choice([0.1, 0.25, 0.001, 1e-6, 3.0])
    k = size() // w
    a = np.arange(start, start + step * k, step, dtype=dt)[:k]
    if w == 4:
        s32 = np.float32(start); d = float(np.float32(np.float32(start + step) - s32))
        rec = dict(Op=4, Size=a.nbytes, Width=4, FStart=float(s32), FStep=d)
    else:
        rec = dict(Op=4, Size=a.nbytes, Width=8, FStart=start, FStep=(start + step) - start)
    add(a.tobytes(), f"arange-f{8*w}", "pos", rec, lane3=True)

def records():
    text = bytes(R.choice(b"abcdefghij ") for _ in range(R.choice([12, 40, 90])))
    fmt = "<IQ%dsH" % len(text); L = struct.calcsize(fmt)
    k = size() // L
    i0, t0, dt = R.randrange(1 << 20), R.randrange(1 << 40), R.choice([1000, 60000])
    data = b"".join(struct.pack(fmt, i0 + i, t0 + i * dt, text, 7) for i in range(k))
    tpl = struct.pack(fmt, 0, 0, text, 7)
    add(data, "records", "pos", dict(Op=5, Size=len(data), Pat=b64(tpl),
        Fields=[dict(At=0, Width=4, Start=i0, Step=1), dict(At=4, Width=8, Start=t0, Step=dt)]), lane3=True)

# ---- held-out only: unseen families and unseen structures -------------------------
def go_family(fam):
    seed = R.randrange(1 << 63); n = size()
    data = subprocess.run([heldgen, fam, str(seed), str(n)], check=True, capture_output=True).stdout
    cls = "neg" if fam == "chacha8" else "unseen"
    add(data, "go-" + fam, cls, hint=seed, note="unseen family" if cls == "unseen" else "crypto stream, negative only")

def np_unseen(name):
    seed = R.randrange(1 << 32); n = size()
    bg = {"sfc64": np.random.SFC64, "mt19937": np.random.MT19937}[name](seed)
    add(np.random.Generator(bg).bytes(n), "np-" + name, "unseen", hint=seed, note="unseen family")

def xoshiro():
    s = [R.randrange(1, 1 << 64) for _ in range(4)]; n = size(); M = 2**64 - 1; out = bytearray()
    rotl = lambda x, k: ((x << k) | (x >> (64 - k))) & M
    for _ in range((n + 7) // 8):
        r = (rotl((s[1] * 5) & M, 7) * 9) & M; t = (s[1] << 17) & M
        s[2] ^= s[0]; s[3] ^= s[1]; s[1] ^= s[2]; s[0] ^= s[3]; s[2] ^= t; s[3] = rotl(s[3], 45)
        out += struct.pack("<Q", r)
    add(bytes(out[:n]), "xoshiro256ss", "unseen", hint=s[0], note="unseen family")

def mesh_y():
    W = R.choice([64, 300]); H = size() // (4 * W)
    _, Y = np.meshgrid(np.arange(W, dtype=np.int32), np.arange(H, dtype=np.int32))
    add(Y.tobytes(), "meshgrid-y", "unseen", note="repeat structure outside the op set (compressible)")

def linspace():
    k = size() // 8
    add(np.linspace(0.0, R.choice([1.0, 7.0, 3.3]), k).tobytes(), "linspace-f64", "unseen",
        note="endpoint-forced last element; arange op is not exact")

def records_nonramp():
    k = size() // 16
    data = b"".join(struct.pack("<IIQ", i, (i * i) & 0xFFFFFFFF, 99) for i in range(k))
    add(data, "records-square", "unseen", note="quadratic field outside the op set")

def csv_ramp():
    n = size(); s = "".join(f"{i}\n" for i in range(n // 3))
    add(s.encode()[:n], "text-ramp", "unseen", note="decimal text ramp outside the op set")

# ---- negatives ---------------------------------------------------------------------------
def git_blob(i):
    revs = subprocess.run(["git", "-C", ENG, "rev-list", "--max-count=400", "HEAD", "--", "zeros3.go"],
                          capture_output=True, text=True).stdout.split()
    rev = revs[(cseed * 7 + i * 37) % len(revs)]
    b = subprocess.run(["git", "-C", ENG, "show", rev + ":zeros3.go"], capture_output=True).stdout
    return b

def negatives(k):
    srcs = git_blob(k)
    n = size()
    add(os.urandom(n), "opaque-urandom", "neg")
    add(hashlib.shake_256(b"f42-%d-%d" % (cseed, k)).digest(size()), "shake256-stream", "neg", note="crypto stream, negative only")
    text = srcs[: 8 << 20]
    add(gzip.compress(text[: size() * 4], 6)[: size()], "gzip", "neg")
    add(lzma.compress(text[: size() * 4])[: size()], "xz", "neg")
    key = os.urandom(32).hex(); iv = os.urandom(16).hex()   # key discarded
    enc = subprocess.run(["openssl", "enc", "-aes-256-ctr", "-K", key, "-iv", iv], input=text[: size()],
                         capture_output=True, check=True).stdout
    add(enc, "aes-ctr-payload", "neg", note="locally encrypted, key discarded")
    add(text[k * 4096: k * 4096 + size()], "workload-source", "neg")
    import glob
    csvs = sorted(glob.glob(os.path.dirname(np.__file__) + "/_core/tests/data/umath-validation-set-*.csv"))
    vals = []
    for line in open(csvs[(cseed + k) % len(csvs)]):
        p = line.strip().split(",")
        if len(p) == 4 and p[0] == "np.float32":
            vals += [int(p[1], 16), int(p[2], 16)]
    add(np.array(vals, dtype=np.uint32).tobytes()[: size()], "real-f32-array", "neg")
    pq = sorted(glob.glob(ENG + "/testdata/p7/*.parquet") + glob.glob(ENG + "/testing-harnesses/z3/*/testdata/*.parquet"))
    add(open(pq[(cseed + k) % len(pq)], "rb").read()[: size()], "parquet", "neg")

if split == "dev":
    for ex in (False, True):
        for _ in range(2): py_mt(ex); np_pcg(ex); np_philox(ex); splitmix(ex)
    for _ in range(3): const(); periodic(); iramp(); framp(); records()
    for k in range(2): negatives(k)
else:
    for ex in (False, True, True):
        for _ in range(2): py_mt(ex); np_pcg(ex); np_philox(ex); splitmix(ex)
    for _ in range(5): const(); periodic(); iramp(); framp(); records()
    for _ in range(2):
        go_family("pcg"); go_family("chacha8"); np_unseen("sfc64"); np_unseen("mt19937"); xoshiro()
        mesh_y(); linspace(); records_nonramp(); csv_ramp()
    for k in range(3): negatives(k)
    # two large generated objects for admission economics
    for fam in ("np-philox", "py-mt"):
        n = 64 << 20; seed = R.randrange(1 << 32)
        if fam == "py-mt":
            add(random.Random(seed).randbytes(n), "py-mt-randbytes", "pos",
                dict(Op=20, Size=n, Seed=b64(seed_bytes(seed))), hint=seed, note="large")
        else:
            g = np.random.Generator(np.random.Philox(key=seed)); st = g.bit_generator.state["state"]
            add(g.bytes(n), "np-philox", "pos", dict(Op=17, Size=n, Key=[int(x) for x in st["key"]],
                Ctr=[int(x) for x in st["counter"]]), hint=seed, note="large")

order = list(range(len(objs))); R.shuffle(order)
truth = []
for idx, o in zip(order, objs):
    name = "o_%03d.bin" % idx
    open(os.path.join(out, name), "wb").write(o["data"])
    t = {k: v for k, v in o.items() if k != "data"}
    t.update(name=name, size=len(o["data"]), sha256=hashlib.sha256(o["data"]).hexdigest())
    truth.append(t)
truth.sort(key=lambda t: t["name"])
json.dump(truth, open(os.path.join(out + ".truth.json"), "w"), indent=1)
print(split, len(truth), "objects", sum(t["size"] for t in truth), "bytes")
