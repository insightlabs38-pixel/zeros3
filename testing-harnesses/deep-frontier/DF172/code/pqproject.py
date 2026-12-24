"""pqproject: build an exact column projection of a Parquet object held by a ZeroS3 server.

The result is a new, valid Parquet file whose column chunk bytes (pages, dictionary pages, page
indexes and Bloom filters) are byte ranges of the source, unchanged; only the footer is new
(offsets moved, other columns left out). It is made with the server's compose (POST
/_zeros3/v1/compose): no data byte passes through this client, the source is pinned by ETag, and
the server checks the declared size and SHA-256 before it publishes. Only the footer, read with two
range GETs, is parsed here (Thrift compact, inert data; nothing is executed).

  pqproject.py --endpoint http://127.0.0.1:9000 --src tlc/a.parquet --dst tlc/a.fare.parquet --columns fare_amount,tip_amount
  pqproject.py --local SRC.parquet --columns ... --out OUT.parquet     (same construction on local files, for the oracle)

Limits: unencrypted files; flat schemas, or whole top-level fields of nested ones; the ARROW:schema
entry is rewritten for the kept fields when pyarrow is installed (else dropped), the pandas entry dropped; sorting_columns that
name a dropped column are dropped.
"""
import argparse, base64, hashlib, io, json, os, struct, sys, urllib.request

# ---- Thrift compact: decode to a generic tree and encode it back -------------------------------
STOP, BTRUE, BFALSE, BYTE, I16, I32, I64, DOUBLE, BINARY, LIST, SET, MAP, STRUCT = 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12

class R:
    def __init__(s, b): s.b, s.i = b, 0
    def byte(s):
        x = s.b[s.i]; s.i += 1; return x
    def varint(s):
        v = sh = 0
        while True:
            x = s.byte(); v |= (x & 0x7f) << sh; sh += 7
            if x < 0x80: return v
    def zz(s): v = s.varint(); return (v >> 1) ^ -(v & 1)

def rval(r, t):
    if t in (BTRUE, BFALSE): return t == BTRUE
    if t == BYTE: return r.byte()
    if t in (I16, I32, I64): return r.zz()
    if t == DOUBLE: v = r.b[r.i:r.i + 8]; r.i += 8; return v
    if t == BINARY: n = r.varint(); v = bytes(r.b[r.i:r.i + n]); r.i += n; return v
    if t in (LIST, SET):
        h = r.byte(); n, et = h >> 4, h & 15
        if n == 15: n = r.varint()
        if et in (BTRUE, BFALSE): return (et, [r.byte() == 1 for _ in range(n)])
        return (et, [rval(r, et) for _ in range(n)])
    if t == STRUCT: return rstruct(r)
    raise ValueError("unsupported thrift type %d" % t)

def rstruct(r):
    out, last = [], 0
    while True:
        h = r.byte()
        if h == 0: return out
        t, d = h & 15, h >> 4
        fid = last + d if d else r.zz()
        last = fid
        out.append([fid, BTRUE if t in (BTRUE, BFALSE) else t, rval(r, t)])

class W:
    def __init__(s): s.o = bytearray()
    def varint(s, v):
        while True:
            if v < 0x80: s.o.append(v); return
            s.o.append((v & 0x7f) | 0x80); v >>= 7
    def zz(s, v): s.varint((v << 1) ^ (v >> 63))

def wval(w, t, v):
    if t == BYTE: w.o.append(v & 0xff)
    elif t in (I16, I32, I64): w.zz(v)
    elif t == DOUBLE: w.o += v
    elif t == BINARY: w.varint(len(v)); w.o += v
    elif t in (LIST, SET):
        et, items = v
        if len(items) < 15: w.o.append(len(items) << 4 | et)
        else: w.o.append(0xf0 | et); w.varint(len(items))
        for x in items:
            if et in (BTRUE, BFALSE): w.o.append(1 if x else 2)
            else: wval(w, et, x)
    elif t == STRUCT: wstruct(w, v)
    else: raise ValueError(t)

def wstruct(w, fields):
    last = 0
    for fid, t, v in sorted(fields, key=lambda f: f[0]):
        ct = (BTRUE if v else BFALSE) if t in (BTRUE, BFALSE) else t
        if 0 < fid - last <= 15: w.o.append((fid - last) << 4 | ct)
        else: w.o.append(ct); w.zz(fid)
        last = fid
        if t not in (BTRUE, BFALSE): wval(w, t, v)
    w.o.append(0)

def get(st, fid):
    for f in st:
        if f[0] == fid: return f[2]
    return None
def put(st, fid, t, v):
    for f in st:
        if f[0] == fid: f[1], f[2] = t, v; return
    st.append([fid, t, v])
def drop(st, fid): st[:] = [f for f in st if f[0] != fid]

# ---- projection -------------------------------------------------------------------------------
def leaves_of(schema):
    """Top-level fields with the leaf ordinals under each, from the depth-first SchemaElement list."""
    tops, pos, leaf = [], 1, 0
    def walk(i):
        nonlocal leaf
        nch = get(schema[i], 5) or 0
        if nch == 0:
            leaf += 1; return i + 1, [leaf - 1]
        j, ls = i + 1, []
        for _ in range(nch):
            j, l2 = walk(j); ls += l2
        return j, ls
    for _ in range(get(schema[0], 5)):
        end, ls = walk(pos)
        tops.append((get(schema[pos], 4).decode(), pos, end, ls)); pos = end
    return tops

def project(footer, size, columns):
    fm = rstruct(R(footer))
    if get(fm, 8) is not None: raise SystemExit("encrypted footers are not supported")
    schema = get(fm, 2)[1]
    tops = leaves_of(schema)
    names = [t[0] for t in tops]
    for c in columns:
        if c not in names: raise SystemExit("no top-level field %r" % c)
    keep_tops = [t for t in tops if t[0] in columns]
    keep_leaves = [l for t in keep_tops for l in t[3]]
    new_schema = [list(map(list, schema[0]))]
    put(new_schema[0], 5, I32, len(keep_tops))
    for _, a, b, _ in keep_tops: new_schema += schema[a:b]
    put(fm, 2, LIST, (STRUCT, new_schema))
    # Data spans in the new file, in row group then column order; indexes and Bloom filters after.
    ranges, pos = [("data", b"PAR1")], 4
    extra = []  # (src_off, length, setter) for page indexes and Bloom filters
    rgs = get(fm, 4)[1]
    remap = {old: new for new, old in enumerate(keep_leaves)}
    for rg in rgs:
        cols = get(rg, 1)[1]
        new_cols, comp, unc, first = [], 0, 0, None
        for li in keep_leaves:
            cc = cols[li]
            if get(cc, 1) is not None: raise SystemExit("column chunks in other files are not supported")
            md = get(cc, 3)
            dpo, dio = get(md, 9), get(md, 11)
            start = dio if dio is not None and dio > 0 and dio < dpo else dpo
            ln = get(md, 7)
            ranges.append(("src", start, ln))
            delta = pos - start
            put(md, 9, I64, dpo + delta)
            if dio is not None and dio > 0 and dio < dpo: put(md, 11, I64, dio + delta)
            if get(md, 10) is not None: put(md, 10, I64, get(md, 10) + delta)
            put(cc, 2, I64, pos)
            first = pos if first is None else first
            pos += ln; comp += ln; unc += get(md, 6)
            for off_f, len_f, holder in ((4, 5, cc), (6, 7, cc), (14, 15, md)):
                o, l = get(holder, off_f), get(holder, len_f)
                if o is not None and l:
                    extra.append((o, l, holder, off_f))
                elif o is not None:
                    drop(holder, off_f)  # a Bloom filter without a length: leave it out
            new_cols.append(cc)
        put(rg, 1, LIST, (STRUCT, new_cols))
        put(rg, 2, I64, unc)
        put(rg, 6, I64, comp)
        if first is not None: put(rg, 5, I64, first)
        sc = get(rg, 4)
        if sc is not None:
            items = []
            for s in sc[1]:
                ci = get(s, 1)
                if ci in remap: s2 = [list(f) for f in s]; put(s2, 1, I32, remap[ci]); items.append(s2)
            if items: put(rg, 4, LIST, (STRUCT, items))
            else: drop(rg, 4)
    for o, l, holder, off_f in extra:
        ranges.append(("src", o, l)); put(holder, off_f, I64, pos); pos += l
    co = get(fm, 7)
    if co is not None: put(fm, 7, LIST, (co[0], [co[1][i] for i in keep_leaves]))
    kv = get(fm, 5)
    if kv is not None:
        items = []
        for k in kv[1]:
            key = get(k, 1)
            if key == b"pandas": continue
            if key == b"ARROW:schema":
                v = arrow_schema_subset(get(k, 2), [names.index(c) for c in names if c in columns])
                if v is None: continue
                k = [list(f) for f in k]; put(k, 2, BINARY, v)
            items.append(k)
        if items: put(fm, 5, LIST, (STRUCT, items))
        else: drop(fm, 5)
    w = W(); wstruct(w, fm)
    tail = bytes(w.o) + struct.pack("<I", len(w.o)) + b"PAR1"
    ranges.append(("data", tail))
    return ranges, pos + len(tail)

def arrow_schema_subset(b64, keep):
    """The ARROW:schema entry for the kept top-level fields (pyarrow, if installed, else left out)."""
    try:
        import pyarrow as pa
    except ImportError:
        return None
    raw = base64.b64decode(b64)
    sch = pa.ipc.read_schema(pa.py_buffer(raw))
    sub = pa.schema([sch.field(i) for i in keep], metadata=sch.metadata)
    return base64.b64encode(sub.serialize().to_pybytes())

def materialize(src_bytes, ranges):
    out = bytearray()
    for r in ranges:
        out += r[1] if r[0] == "data" else src_bytes[r[1]:r[1] + r[2]]
    return bytes(out)

# ---- server side --------------------------------------------------------------------------------
def signed(method, url, body=b"", headers=None):
    import botocore.auth, botocore.awsrequest, botocore.credentials
    creds = botocore.credentials.Credentials("AKIAZEROS3EXAMPLE01", "zeros3exampleSecretKeyForM1TestingOnly01")
    req = botocore.awsrequest.AWSRequest(method=method, url=url, data=body, headers=headers or {})
    req.headers["x-amz-content-sha256"] = hashlib.sha256(body).hexdigest()
    botocore.auth.SigV4Auth(creds, "s3", "us-east-1").add_auth(req)
    r = urllib.request.Request(url, data=body if method != "GET" else None, method=method, headers=dict(req.headers))
    with urllib.request.urlopen(r) as resp:
        return resp.status, resp.headers, resp.read()

def footer_of(ep, key):
    _, h, tail = signed("GET", f"{ep}/{key}", headers={"Range": "bytes=-8"})
    size = int(h["Content-Range"].split("/")[1]); etag = h["ETag"].strip('"')
    if tail[4:] != b"PAR1": raise SystemExit("not a Parquet file")
    fl = struct.unpack("<I", tail[:4])[0]
    _, h2, foot = signed("GET", f"{ep}/{key}", headers={"Range": f"bytes={size-8-fl}-{size-9}"})
    if h2["ETag"].strip('"') != etag: raise SystemExit("source changed between reads")
    return foot, size, etag

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--endpoint"); ap.add_argument("--src"); ap.add_argument("--dst")
    ap.add_argument("--local"); ap.add_argument("--out")
    ap.add_argument("--columns", required=True)
    a = ap.parse_args()
    cols = a.columns.split(",")
    if a.local:
        b = open(a.local, "rb").read(); fl = struct.unpack("<I", b[-8:-4])[0]
        ranges, size = project(b[-8 - fl:-8], len(b), cols)
        out = materialize(b, ranges); assert len(out) == size
        open(a.out, "wb").write(out)
        print(json.dumps({"out": a.out, "size": size, "sha256": hashlib.sha256(out).hexdigest(), "pieces": len(ranges)}))
        return
    foot, size, etag = footer_of(a.endpoint, a.src)
    ranges, out_size = project(foot, size, cols)
    sb, sk = a.src.split("/", 1); db, dk = a.dst.split("/", 1)
    req = {"compose_version": 1, "bucket": db, "key": dk, "content_type": "application/vnd.apache.parquet",
           "sources": [{"bucket": sb, "key": sk, "etag": etag}],
           "ranges": [{"data": base64.b64encode(r[1]).decode()} if r[0] == "data" else {"source": 0, "offset": r[1], "length": r[2]} for r in ranges],
           "size": out_size}
    body = json.dumps(req).encode()
    st, _, resp = signed("POST", f"{a.endpoint}/_zeros3/v1/compose", body, {"Content-Type": "application/json"})
    res = json.loads(resp)
    res["recipe"] = {"source": a.src, "source_etag": etag, "columns": cols, "pieces": len(ranges)}
    print(json.dumps(res))

if __name__ == "__main__":
    main()
