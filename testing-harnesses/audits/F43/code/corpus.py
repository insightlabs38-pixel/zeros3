#!/usr/bin/env python3
"""F43 corpus: mixed and versioned workloads built from independently produced generator streams.

usage: corpus.py <outdir> <split: dev|held> <seed> <eng_dir>

Every workload is a history of versions (each written as a file) plus the producer's own knowledge: the
recipes of the streams it used (ZG42 field names, as F42's corpus) and, per version, the declared extents
(target position, length, base index, base offset) of the generated pieces it placed. Edits are drawn from
random.Random(seed). Stream bytes come from NumPy's PCG64/Philox bit generators, an independent Python
SplitMix64 and NumPy arange/struct, never from the engine. manifest.json records provenance:
  synthetic           whole object from generators plus synthetic edits
  generated+authentic generated streams with authentic intervals (engine source text revisions)
  authentic           real artifacts: zeros3.go revisions, LibreOffice PCM audio, gzip of real text
  control             same edit program over an os.urandom base (no recipe exists)
"""
import base64, gzip, hashlib, json, os, random, struct, subprocess, sys, wave, glob
import numpy as np

out, split, seed, ENG = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
R = random.Random(seed)
os.makedirs(out, exist_ok=True)
W = []
MiB = 1 << 20

def b64(b): return base64.b64encode(b).decode()

# ---------------- independent stream producers ----------------
def pcg(seedv, n, off=0):
    g = np.random.Generator(np.random.PCG64(seedv)); st = g.bit_generator.state["state"]
    s, inc = st["state"], st["inc"]
    data = g.bytes(off + n)[off:]
    return data, dict(Op=19, Size=n, Off=off, Hi=s >> 64, Lo=s & (2**64 - 1), IHi=inc >> 64, ILo=inc & (2**64 - 1))

def philox(key, n, off=0):
    g = np.random.Generator(np.random.Philox(key=key)); st = g.bit_generator.state["state"]
    data = g.bytes(off + n)[off:]
    return data, dict(Op=17, Size=n, Off=off, Key=[int(st["key"][0]), int(st["key"][1])],
                      Ctr=[int(x) for x in st["counter"]])

def splitmix(start, n, off=0):
    M = 2**64 - 1; z = start; buf = bytearray()
    for _ in range((off + n + 7) // 8):
        z = (z + 0x9E3779B97F4A7C15) & M
        x = z; x = ((x ^ (x >> 30)) * 0xBF58476D1CE4E5B9) & M
        x = ((x ^ (x >> 27)) * 0x94D049BB133111EB) & M
        buf += struct.pack("<Q", x ^ (x >> 31))
    return bytes(buf[off:off + n]), dict(Op=18, Size=n, Off=off, Start=start)

def const(b, n): return bytes([b]) * n, dict(Op=1, Size=n, B=b)

def iramp8(start, step, k):
    v = (np.arange(k, dtype=np.uint64) * np.uint64(step) + np.uint64(start))
    return v.astype("<u8").tobytes(), dict(Op=3, Size=8 * k, Width=8, Start=start, Step=step)

def framp(w, start, step, k):
    if w == 8:
        a = np.arange(start, start + step * k, step, dtype=np.float64)[:k]
        return a.tobytes(), dict(Op=4, Size=a.nbytes, Width=8, FStart=start, FStep=(start + step) - start)
    a = np.arange(start, start + step * k, step, dtype=np.float32)[:k]
    s32 = np.float32(start); d = float(np.float32(np.float32(start + step) - s32))
    return a.tobytes(), dict(Op=4, Size=a.nbytes, Width=4, FStart=float(s32), FStep=d)

def records(k):
    text = b"sensor-07,ok,padding-xxxxxxxxxx"
    fmt = "<IQ%dsH" % len(text); i0, t0, dt = 1000, 1700000000000, 1000
    data = b"".join(struct.pack(fmt, i0 + i, t0 + i * dt, text, 7) for i in range(k))
    tpl = struct.pack(fmt, 0, 0, text, 7)
    return data, dict(Op=5, Size=len(data), Pat=b64(tpl), Fields=[dict(At=0, Width=4, Start=i0, Step=1),
                      dict(At=4, Width=8, Start=t0, Step=dt)]), struct.calcsize(fmt)

# ---------------- piece model: target = list of pieces; edits overwrite bytes ----------------
class Ver:
    def __init__(self, pieces):   # pieces: ("g", base, off, n) | ("l", bytes)
        self.pieces = pieces
    def build(self, gens):
        b = bytearray()
        for p in self.pieces:
            b += gens[p[1]][p[2]:p[2] + p[3]] if p[0] == "g" else p[1]
        return b
    def declared(self):
        ext, t = [], 0
        for p in self.pieces:
            n = p[3] if p[0] == "g" else len(p[1])
            if p[0] == "g":
                if ext and ext[-1]["Base"] == p[1] and ext[-1]["TPos"] + ext[-1]["N"] == t and ext[-1]["Off"] + ext[-1]["N"] == p[2]:
                    ext[-1]["N"] += n
                else:
                    ext.append(dict(TPos=t, N=n, Base=p[1], Off=p[2]))
            t += n
        return ext

def sparse(b, k):
    for p in R.sample(range(len(b)), min(k, len(b))):
        b[p] ^= R.randrange(1, 256)
    return b

def clustered(b, k, size=4096):
    for _ in range(k):
        p = R.randrange(0, len(b) - size); b[p:p + size] = os.urandom(size)
    return b

def indel_pieces(n, k):
    """k insertions and k deletions over one stream (base 0) of length n -> pieces."""
    cuts = sorted(R.sample(range(4096, n - 4096), 2 * k)); pieces, at = [], 0
    for i, c in enumerate(cuts):
        pieces.append(("g", 0, at, c - at))
        if i % 2 == 0:
            pieces.append(("l", os.urandom(R.randrange(1, 200)))); at = c
        else:
            at = c + R.randrange(1, 200)
    pieces.append(("g", 0, at, n - at))
    return pieces

def git_rev(path, i):
    revs = subprocess.run(["git", "-C", ENG, "rev-list", "--max-count=600", "HEAD", "--", path],
                          capture_output=True, text=True).stdout.split()
    return subprocess.run(["git", "-C", ENG, "show", revs[i % len(revs)] + ":" + path], capture_output=True).stdout

def add(wid, family, prov, recipes, gens, vers, note="", control=False, raw=None):
    d = os.path.join(out, wid); os.makedirs(d, exist_ok=True); vs = []
    for i, v in enumerate(vers):
        data = raw[i] if raw else bytes(v[0].build(gens) if isinstance(v, tuple) else v.build(gens))
        if raw is None and isinstance(v, tuple):
            data = bytes(v[1])
        f = os.path.join(d, "v%d.bin" % i)
        open(f, "wb").write(data)
        dec = None if raw else (v[0] if isinstance(v, tuple) else v).declared()
        vs.append(dict(file=f, size=len(data), sha256=hashlib.sha256(data).hexdigest(), declared=dec))
    W.append(dict(id=wid, split=split, family=family, provenance=prov, recipes=recipes, versions=vs,
                  control=control, note=note))

def V(pieces, edit=None, gens=None):
    """version with an edit program applied after the piece build; returns (Ver, bytes)."""
    v = Ver(pieces); b = v.build(gens)
    if edit: b = edit(b)
    return (v, b)

def stream_family(tag, mk, n, densities):
    data, rec = mk(n); gens = [data]
    for k in densities:
        add(f"{tag}-sparse{k}", "sparse", "synthetic", [rec], gens,
            [V([("g", 0, 0, n)], lambda b, k=k: sparse(b, k), gens)])
    return data, rec, gens

if split == "dev":
    n = 16 * MiB
    data, rec, gens = stream_family("pcg", lambda n: pcg(R.randrange(1 << 32), n), n, [10, 100, 1000, 10000, 100000])
    add("pcg-cluster64", "clustered", "synthetic", [rec], gens, [V([("g", 0, 0, n)], lambda b: clustered(b, 64), gens)])
    add("pcg-indel50", "indel", "synthetic", [rec], gens, [V(indel_pieces(n, 50), None, gens)])
    src = git_rev("zeros3.go", 3)
    auth = []
    at = 0
    for i in range(20):
        c = 600 * 1024 * i + 4096; L = R.randrange(8192, 65536)
        auth.append(("g", 0, at, c - at)); s0 = R.randrange(0, len(src) - L); auth.append(("l", src[s0:s0 + L])); at = c + L
    auth.append(("g", 0, at, n - at))
    add("pcg-authentic20", "authentic-intervals", "generated+authentic", [rec], gens, [V(auth, None, gens)])
    # append / truncate: prefix of the stream plus appended application data; header + truncated stream
    add("pcg-append", "append", "synthetic", [rec], gens,
        [V([("g", 0, 0, 10 * MiB), ("l", os.urandom(64 * 1024))], None, gens)])
    hdr = json.dumps({"format": "f43-demo", "shape": [3, 1 << 20], "note": "x" * 300}).encode()
    add("pcg-header-trunc", "header+truncate", "synthetic", [rec], gens,
        [V([("l", hdr), ("g", 0, 0, 7 * MiB + 13)], None, gens)])
    # multiple declared stream extents, header and padding: philox + const padding + splitmix
    a, ra = philox(R.randrange(1 << 63), 4 * MiB); s, rs = splitmix(R.randrange(1 << 63), 4 * MiB); z, rz = const(0, 64 * 1024)
    g3 = [a, s, z]; h2 = b"F43MULTI" + os.urandom(4088)
    pad = 65536 - (len(h2) + len(a)) % 65536
    add("multi-stream", "multi-extent", "synthetic", [ra, rs, rz], g3,
        [V([("l", h2), ("g", 0, 0, len(a)), ("g", 2, 0, pad), ("g", 1, 0, len(s)), ("l", b"END\n")],
           lambda b: sparse(b, 200), g3)])
    # parameter change: v0 = recipe A, v1 = recipe B (no residual), v2 = v1 + 1000 edits
    nb, rb = pcg(R.randrange(1 << 32), 8 * MiB); na, ra2 = data[:8 * MiB], dict(rec, Size=8 * MiB)
    gp = [na, nb]
    add("param-change", "recipe-change", "synthetic", [ra2, rb], gp,
        [V([("g", 0, 0, 8 * MiB)], None, gp), V([("g", 1, 0, 8 * MiB)], None, gp),
         V([("g", 1, 0, 8 * MiB)], lambda b: sparse(b, 1000), gp)])
    # versioned history over one stream, and the same edit program over an os.urandom base (control)
    def history(gens):
        prog = []
        b = bytearray(gens[0]); prog.append((Ver([("g", 0, 0, n)]), bytes(b)))
        b = sparse(b, 100); prog.append((Ver([("g", 0, 0, n)]), bytes(b)))
        b = sparse(b, 100); prog.append((Ver([("g", 0, 0, n)]), bytes(b)))
        b = clustered(b, 8); prog.append((Ver([("g", 0, 0, n)]), bytes(b)))
        return prog
    st = R.getstate(); add("hist-pcg", "history", "synthetic", [rec], gens, history(gens))
    R.setstate(st); rnd = os.urandom(n)
    add("hist-urandom", "history", "control", [], [rnd], history([rnd]), control=True)
    # cross-key: four keys, same stream, independent 1000-byte edit sets
    for j in range(4):
        add(f"xkey-pcg-{j}", "cross-key", "synthetic", [rec], gens, [V([("g", 0, 0, n)], lambda b: sparse(b, 1000), gens)])
    # numeric arrays with value edits (exact; NaN payloads, signed zero, infinities)
    k = MiB
    ir, rir = iramp8(R.randrange(1 << 40), 7, k); gi = [ir]
    def ivals(b):
        a = np.frombuffer(bytes(b), dtype="<u8").copy()
        for p in R.sample(range(k), 1000): a[p] = (int(a[p]) + R.choice([1, -1, 1000, 1 << 33])) & (2**64 - 1)
        return bytearray(a.tobytes())
    add("iramp8-vals1000", "numeric", "synthetic", [rir], gi, [V([("g", 0, 0, 8 * k)], ivals, gi)])
    fr, rfr = framp(8, 0.0, 0.001, k); gf = [fr]
    def fvals(b):
        a = np.frombuffer(bytes(b), dtype="<f8").copy(); u = a.view("<u8")
        for p in R.sample(range(k), 1000):
            c = R.randrange(6)
            if c == 0: u[p] = 0x7FF8000000000000 | R.randrange(1, 1 << 51)   # NaN payload
            elif c == 1: u[p] = 0x8000000000000000                            # -0.0
            elif c == 2: u[p] = 0x7FF0000000000000                            # +inf
            elif c == 3: a[p] = a[p] * 1.0000001                               # relative tweak
            else: u[p] = (int(u[p]) + R.choice([1, -1, 3])) & (2**64 - 1)            # ulp moves
        return bytearray(a.tobytes())
    add("framp64-vals1000", "numeric", "synthetic", [rfr], gf, [V([("g", 0, 0, 8 * k)], fvals, gf)])
    rd, rrd, L = records(8 * MiB // 47); gr = [rd]
    def rvals(b):
        for i in R.sample(range(len(b) // L), 2000):
            b[i * L + 12:i * L + 14] = b"ER"
        return b
    add("records-edits2000", "records", "synthetic", [rrd], gr, [V([("g", 0, 0, len(rd))], rvals, gr)])
    # densification: where the residual stops paying
    for kk in (1000000, 3000000):
        add(f"pcg-sparse{kk}", "sparse", "synthetic", [rec], gens, [V([("g", 0, 0, n)], lambda b, kk=kk: sparse(b, kk), gens)])
    for cov in (25, 75):
        add(f"pcg-cover{cov}", "clustered", "synthetic", [rec], gens,
            [V([("g", 0, 0, n)], lambda b, cov=cov: clustered(b, n * cov // 100 // 4096), gens)])
    def allulp(b):
        u = np.frombuffer(bytes(b), dtype="<u8").copy(); u += np.uint64(1); return bytearray(u.tobytes())
    add("framp64-allulp", "numeric-dense", "synthetic", [rfr], gf, [V([("g", 0, 0, 8 * k)], allulp, gf)])
    mtseed = R.randrange(1 << 40); mt = random.Random(mtseed).randbytes(8 * MiB)
    sb = b""; x = mtseed
    while x: sb += bytes([x & 0xFF]); x >>= 8
    while len(sb) % 4: sb += b"\0"
    rmt = dict(Op=20, Size=8 * MiB, Off=0, Seed=b64(sb))
    add("mt-sparse1000", "sparse-forward-only", "synthetic", [rmt], [mt], [V([("g", 0, 0, 8 * MiB)], lambda b: sparse(b, 1000), [mt])])
else:
    n = 12 * MiB + 3
    data, rec, gens = stream_family("philox", lambda n: philox(R.randrange(1 << 63), n), n, [30, 3000, 300000])
    m = 10 * MiB
    sd, srec = splitmix(R.randrange(1 << 63), m); gs = [sd]
    add("splitmix-cluster16", "clustered", "synthetic", [srec], gs, [V([("g", 0, 0, m)], lambda b: clustered(b, 16, 16384), gs)])
    add("splitmix-indel200", "indel", "synthetic", [srec], gs, [V(indel_pieces(m, 200), lambda b: sparse(b, 50), gs)])
    src = git_rev("zeros3.go", 11); L = 300000
    add("splitmix-authentic-mid", "authentic-intervals", "generated+authentic", [srec], gs,
        [V([("g", 0, 0, 3 * MiB), ("l", src[1000:1000 + L]), ("g", 0, 3 * MiB + L, m - 3 * MiB - L)], None, gs)])
    def history(gens, nn):
        prog = []
        b = bytearray(gens[0]); prog.append((Ver([("g", 0, 0, nn)]), bytes(b)))
        for _ in range(3):
            b = sparse(b, 300); prog.append((Ver([("g", 0, 0, nn)]), bytes(b)))
        return prog
    st = R.getstate(); add("hist-philox", "history", "synthetic", [rec], gens, history(gens, n))
    R.setstate(st); rnd = os.urandom(n)
    add("hist-urandom-h", "history", "control", [], [rnd], history([rnd], n), control=True)
    for j in range(3):
        add(f"xkey-splitmix-{j}", "cross-key", "synthetic", [srec], gs, [V([("g", 0, 0, m)], lambda b: sparse(b, 3000), gs)])
    k = 6 * MiB // 4
    fr, rfr = framp(4, 1.5, 0.25, k); gf = [fr]
    def fvals(b):
        a = np.frombuffer(bytes(b), dtype="<f4").copy(); u = a.view("<u4")
        for p in R.sample(range(k), 3000):
            c = R.randrange(4)
            if c == 0: u[p] = 0x7FC00000 | R.randrange(1, 1 << 22)
            elif c == 1: u[p] = 0x80000000
            else: u[p] = (int(u[p]) + R.choice([1, -1])) & 0xFFFFFFFF
        return bytearray(a.tobytes())
    add("framp32-vals3000", "numeric", "synthetic", [rfr], gf, [V([("g", 0, 0, 4 * k)], fvals, gf)])
    add("splitmix-cover50", "clustered", "synthetic", [srec], gs, [V([("g", 0, 0, m)], lambda b: clustered(b, m // 2 // 4096), gs)])
    add("philox-sparse2000000", "sparse", "synthetic", [rec], gens, [V([("g", 0, 0, n)], lambda b: sparse(b, 2000000), gens)])
    def allulp32(b):
        u = np.frombuffer(bytes(b), dtype="<u4").copy(); u -= np.uint32(1); return bytearray(u.tobytes())
    add("framp32-allulp", "numeric-dense", "synthetic", [rfr], gf, [V([("g", 0, 0, 4 * k)], allulp32, gf)])
    mtseed = R.randrange(1 << 40); mt = random.Random(mtseed).randbytes(6 * MiB)
    sb = b""; x = mtseed
    while x: sb += bytes([x & 0xFF]); x >>= 8
    while len(sb) % 4: sb += b"\0"
    rmt = dict(Op=20, Size=6 * MiB, Off=0, Seed=b64(sb))
    add("mt-sparse300", "sparse-forward-only", "synthetic", [rmt], [mt], [V([("g", 0, 0, 6 * MiB)], lambda b: sparse(b, 300), [mt])])

# ---------------- authentic and negative histories (no recipe) ----------------
ri = 0 if split == "dev" else 40
revs = [git_rev("zeros3.go", ri + 2 * i) for i in range(4)][::-1]
def add_raw(wid, family, prov, datas, note=""):
    d = os.path.join(out, wid); os.makedirs(d, exist_ok=True); vs = []
    for i, data in enumerate(datas):
        f = os.path.join(d, "v%d.bin" % i); open(f, "wb").write(data)
        vs.append(dict(file=f, size=len(data), sha256=hashlib.sha256(data).hexdigest(), declared=None))
    W.append(dict(id=wid, split=split, family=family, provenance=prov, recipes=[], versions=vs, control=True, note=note))
add_raw("git-zeros3go", "history", "authentic", revs, "four real revisions of zeros3.go, oldest first")
add_raw("gzip-text", "compressed", "authentic", [gzip.compress(revs[-1], 6)], "gzip -6 of a zeros3.go revision")
pcm = b""
for f in sorted(glob.glob("/usr/lib/libreoffice/share/gallery/sounds/*.wav"))[: (12 if split == "dev" else 99)][(0 if split == "dev" else 12):]:
    with wave.open(f) as w:
        if w.getsampwidth() == 2: pcm += w.readframes(w.getnframes())
a = np.frombuffer(pcm[: len(pcm) // 2 * 2], dtype="<i2").copy(); v1 = a.copy()
s0 = R.randrange(0, len(a) // 2); v1[s0:s0 + len(a) // 8] = (v1[s0:s0 + len(a) // 8].astype(np.int32) * 9 // 10).astype("<i2")
add_raw("pcm-audio", "numeric-authentic", "authentic", [a.tobytes(), v1.tobytes()],
        "LibreOffice gallery PCM16 sounds concatenated; v1 = 10% gain cut on one eighth")
json.dump(W, open(os.path.join(out, "manifest.json"), "w"), indent=1)
print(len(W), "workloads")
