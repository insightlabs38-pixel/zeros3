#!/usr/bin/env python3
"""Independent codec of DF244 typed record collections, Python standard library only, written from the format contract.

  python3 -I ztr.py check EXPORT [GEN=SCAN.jsonl ...]

EXPORT is a full `zeros3 records export` of a typed collection. For every generation it holds: the schemas are parsed, coded again and
compared byte for byte; every key and row is decoded by the schema that wrote it, coded again from its values alone (order code, states,
decimal floats, which values are large) and compared; large values are found, sized and hashed; nothing else may be in the map.
Each GEN=SCAN.jsonl (`zeros3 typed scan ID -gen GEN`) must give the same rows in the same order, resolved to that generation's schema.
File, root and node reading below the typed layer is DF236's zrx_read.py.
"""
import base64, datetime, decimal, hashlib, json, math, os, struct, sys
import types
from fractions import Fraction

zrx = types.ModuleType("zrx_read")  # a script: its functions, without the call of main that ends it
with open(os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", "DF236", "code", "zrx_read.py")) as src:
    exec(src.read().rsplit("\nmain()", 1)[0], zrx.__dict__)

KINDS = ["", "int32", "int64", "uint32", "uint64", "bool", "float32", "float64", "text", "binary", "timestamp", "decimal"]
MISSING, EPOCH = type("Missing", (), {"__repr__": lambda s: "MISSING"})(), datetime.datetime(1970, 1, 1)
NAN = struct.unpack(">d", bytes.fromhex("7ff8000000000000"))[0]

def need(ok, why):
    if not ok:
        sys.exit("ztr: " + why)

def uv(n):
    o = bytearray()
    while n > 127:
        o.append(n & 127 | 128); n >>= 7
    return bytes(o) + bytes([n])

class R:
    def __init__(s, b): s.b, s.i = b, 0
    def take(s, n):
        need(s.i + n <= len(s.b), "short"); x = s.b[s.i:s.i + n]; s.i += n; return x
    def uv(s):
        x, i = zrx.uvarint(s.b, s.i); need(s.b[i - 1] or i == s.i + 1, "uvarint form"); s.i = i; return x
    def done(s): return s.i == len(s.b)

zig = lambda n: n * 2 if n >= 0 else -n * 2 - 1
zag = lambda u: u // 2 if u % 2 == 0 else -(u // 2) - 1

def float_code(v):
    """e, m with v the float64 nearest to m / 10^e, |m| < 10^15 and e the least, by exact arithmetic on the shortest decimal."""
    if math.isfinite(v) and not (v == 0 and math.copysign(1, v) < 0):
        sign, digits, exp = decimal.Decimal(repr(v)).normalize().as_tuple()
        m = int("".join(map(str, digits))) * (10 ** exp if exp > 0 else 1)
        e = max(0, -exp) if m else 0
        if m < 10 ** 15 and e <= 22:
            return e, -m if sign else m
    return None

def put(f, v):
    k = f["kind"]
    if k in ("int32", "int64", "timestamp", "decimal"): return uv(zig(v))
    if k in ("uint32", "uint64"): return uv(v)
    if k == "bool": return bytes([v])
    if k == "float32": return struct.pack("<f", v) if v == v else bytes.fromhex("0000c07f")
    if k == "float64":
        c = float_code(v)
        return bytes([c[0]]) + uv(zig(c[1])) if c else b"\xff" + struct.pack("<d", v if v == v else NAN)
    return uv(len(v) * 2) + v

class Large:
    def __init__(s, size, sha): s.size, s.sha = size, sha

def get(f, r):
    k = f["kind"]
    if k in ("int32", "int64", "timestamp", "decimal"): return zag(r.uv())
    if k in ("uint32", "uint64"): return r.uv()
    if k == "bool": return r.take(1)[0]
    if k == "float32": return struct.unpack("<f", r.take(4))[0]
    if k == "float64":
        e = r.take(1)[0]
        if e == 255: return struct.unpack("<d", r.take(8))[0]
        need(e <= 22, "float form"); return float(Fraction(zag(r.uv()), 10 ** e))
    n = r.uv()
    return Large(n // 2, r.take(32)) if n & 1 else r.take(n // 2)

def order(f, v):
    k = f["kind"]
    if k == "bool": return b"\x3b" if v else b"\x3a"
    if k in ("float32", "float64"):
        fmt, tag = (">f", b"\x38") if k == "float32" else (">d", b"\x39")
        b = struct.pack(fmt, v if v == v else NAN)
        return tag + (bytes(255 - c for c in b) if b[0] & 128 else bytes([b[0] | 128]) + b[1:])
    if k in ("text", "binary"): return (b"\x05" if k == "text" else b"\x04") + v.replace(b"\0", b"\0\xff") + b"\0"
    m = abs(v); n = (m.bit_length() + 7) // 8; b = m.to_bytes(n, "big")
    return bytes([0x20 - n]) + bytes(255 - c for c in b) if v < 0 else bytes([0x20 + n]) + b

def unorder(f, r):
    k, tag = f["kind"], r.take(1)[0]
    if k == "bool": need(tag in (0x3a, 0x3b), "bool key"); return tag - 0x3a
    if k in ("float32", "float64"):
        n, want, fmt = (4, 0x38, ">f") if k == "float32" else (8, 0x39, ">d")
        need(tag == want, "float key"); b = r.take(n)
        return struct.unpack(fmt, bytes([b[0] & 127]) + b[1:] if b[0] & 128 else bytes(255 - c for c in b))[0]
    if k in ("text", "binary"):
        need(tag == (5 if k == "text" else 4), "bytes key"); o = bytearray()
        while True:
            c = r.take(1)[0]
            if c == 0:
                if r.i < len(r.b) and r.b[r.i] == 255: r.i += 1
                else: return bytes(o)
            o.append(c)
    need(0x10 <= tag <= 0x30, "integer key"); n = tag - 0x20; b = r.take(abs(n))
    return -int.from_bytes(bytes(255 - c for c in b), "big") if n < 0 else int.from_bytes(b, "big")

def schema(b):
    r = R(b); need(r.take(4) == b"ZTS1", "schema magic")
    x = {"n": r.uv(), "next": r.uv(), "fields": []}
    for _ in range(r.uv()):
        f = {"id": r.uv()}; t = r.take(1)[0]; f["kind"] = KINDS[t]; f["p"], f["s"] = (r.take(2) if t == 11 else (0, 0))
        fl = r.take(1)[0]; f["null"], f["opt"] = bool(fl & 1), bool(fl & 2); f["since"] = r.uv(); f["name"] = r.take(r.uv()).decode()
        f["def"] = (None if fl & 16 else get(f, r)) if fl & 4 else MISSING
        f["init"] = (None if fl & 32 else get(f, r)) if fl & 8 else MISSING
        x["fields"].append(f)
    x["key"] = [r.uv() for _ in range(r.uv())]
    need(r.done() and schema_bytes(x) == b, "schema is not canonical")
    x["by"] = {f["id"]: f for f in x["fields"]}; x["kf"] = [x["by"][i] for i in x["key"]]; x["vf"] = [f for f in x["fields"] if f["id"] not in x["key"]]
    return x

def schema_bytes(x):
    b = b"ZTS1" + uv(x["n"]) + uv(x["next"]) + uv(len(x["fields"]))
    for f in x["fields"]:
        t = KINDS.index(f["kind"]); d, i = f["def"], f["init"]
        fl = f["null"] | f["opt"] << 1 | (d is not MISSING) << 2 | (i is not MISSING) << 3 | (d is None) << 4 | (i is None) << 5
        b += uv(f["id"]) + bytes([t]) + (bytes([f["p"], f["s"]]) if t == 11 else b"") + bytes([fl]) + uv(f["since"]) + uv(len(f["name"].encode())) + f["name"].encode()
        for v in (d, i):
            if v is not MISSING and v is not None: b += put(f, v)
    return b + uv(len(x["key"])) + b"".join(map(uv, x["key"]))

def row_values(x, b):
    r = R(b); need(r.uv() == x["n"], "row schema")
    bits = sum(f["null"] + f["opt"] for f in x["vf"]); st = int.from_bytes(r.take((bits + 7) // 8), "little"); out = {}
    for f in x["vf"]:
        s = 2
        if f["null"] and f["opt"]: s, st = st & 3, st >> 2
        elif f["null"] or f["opt"]: s, st = (2 if st & 1 else 1 if f["null"] else 0), st >> 1
        out[f["id"]] = (MISSING, None, 0)[s] if s < 2 else get(f, r)
    need(st == 0 and r.done(), "row end")
    return out

def row_bytes(x, vals):
    """vals: whole values, large ones as their bytes. Returns the row and {field ID: bytes} of what is large."""
    st = at = 0; parts, lens = {}, {}
    for f in x["vf"]:
        v = vals[f["id"]]; s = 0 if v is MISSING else 1 if v is None else 2
        if f["null"] and f["opt"]: st |= s << at; at += 2
        elif f["null"] or f["opt"]: st |= (s == 2) << at; at += 1
        if s == 2:
            parts[f["id"]] = put(f, v)
            if f["kind"] in ("text", "binary"): lens[f["id"]] = len(v)
    head = uv(x["n"]) + st.to_bytes((at + 7) // 8, "little"); large = {}
    while len(head) + sum(map(len, parts.values())) > 1024:
        c = [(-n, i) for i, n in lens.items() if n > 128 and i not in large]
        if not c: break
        i = min(c)[1]; large[i] = vals[i]; parts[i] = uv(len(vals[i]) * 2 + 1) + hashlib.sha256(vals[i]).digest()
    return head + b"".join(parts[f["id"]] for f in x["vf"] if f["id"] in parts), large

def from_json(f, v):
    k = f["kind"]
    if v is None: return None
    if k == "decimal":
        d = decimal.Decimal(v).scaleb(f["s"], decimal.Context(prec=60)); need(d == int(d), "decimal text"); return int(d)
    if k in ("float32", "float64"):
        x = float(v); return struct.unpack("<f", struct.pack("<f", x))[0] if k == "float32" else x
    if k == "text": return v.encode()
    if k == "binary": return base64.b64decode(v, validate=True)
    if k == "timestamp": return (datetime.datetime.fromisoformat(v[:-1]) - EPOCH) // datetime.timedelta(microseconds=1)
    return int(v)

def same(a, b):
    if isinstance(a, float) and isinstance(b, float): return struct.pack(">d", a if a == a else NAN) == struct.pack(">d", b if b == b else NAN)
    return a is b if a is MISSING or b is MISSING else a == b

def main():
    need(len(sys.argv) > 2 and sys.argv[1] == "check", __doc__)
    head, blobs, roots = zrx.read_file(sys.argv[2]); need(not head.get("base"), "a full export is needed")
    scans = dict(a.split("=", 1) for a in sys.argv[3:])
    for b in roots:
        need(b[:8] == b"ZS3RECRT" and zrx.crc32c(b[:-4]) == struct.unpack("<I", b[-4:])[0] and b[8:10] == b"\2\0", "a typed root")
        gen = struct.unpack_from("<Q", b, 32)[0]; o = 16 + 16 + 24 + 32 + 16 + 8 + 32; total = struct.unpack_from("<Q", b, o)[0]; o += 24
        tree = (b[o:o + 32], struct.unpack_from("<I", b, o + 32)[0], b[o + 36]); n, sha, rows = struct.unpack_from("<I32sQ", b, o + 37)
        recs = []; zrx.walk(blobs, tree, recs); need(len(recs) == total, "record count"); m = dict(recs)
        xs = [schema(m.pop(b"\0" + struct.pack(">I", i))) for i in range(1, n + 1)]
        x = xs[-1]; need(hashlib.sha256(schema_bytes(x)).digest() == sha, "schema digest")
        keys = [k for k, _ in recs if k[:1] == b"\x10"]; need(len(keys) == rows, "row count"); nlarge, h = 0, hashlib.sha256()
        scan = open(scans[str(gen)]) if str(gen) in scans else None
        for k in keys:
            raw = m.pop(k); r = R(k[1:]); kv = [unorder(f, r) for f in x["kf"]]
            need(r.done() and b"".join(order(f, v) for f, v in zip(x["kf"], kv)) == k[1:], "key is not canonical")
            w = xs[zrx.uvarint(raw, 0)[0] - 1]; vals = row_values(w, raw)
            for i, v in list(vals.items()):
                if isinstance(v, Large):
                    vals[i] = m.pop(b"\x20" + struct.pack(">I", i) + k[1:]); nlarge += 1
                    need(len(vals[i]) == v.size and hashlib.sha256(vals[i]).digest() == v.sha, "large value")
            again, large = row_bytes(w, vals); need(again == raw, "row is not canonical: %r" % k); h.update(k + raw)
            if scan:
                got = json.loads(scan.readline(), parse_float=str, object_pairs_hook=lambda p: (need(len(dict(p)) == len(p), "names"), dict(p))[1])
                want = dict(zip(x["key"], kv))
                for f in x["vf"]:
                    want[f["id"]] = vals[f["id"]] if f["id"] in w["by"] else f["init"] if f["since"] > w["n"] else MISSING
                for f in x["fields"]:
                    g = from_json(f, got.pop(f["name"])) if f["name"] in got else MISSING
                    need(same(g, want[f["id"]]), "generation %d, key %r, field %s: %r, decoded %r" % (gen, kv, f["name"], g, want[f["id"]]))
                need(not got, "a name that is no field")
        need(not m, "%d records that nothing names" % len(m)); need(not scan or scan.readline() == "", "the scan has more rows")
        print("generation %d: schema %d of %d fields, %d rows, %d large values, rows sha256 %s%s" % (gen, n, len(x["fields"]), rows, nlarge, h.hexdigest(), ", equal to the scan" if scan else ""))

if __name__ == "__main__":
    main()
