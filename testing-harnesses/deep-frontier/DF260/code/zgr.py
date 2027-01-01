#!/usr/bin/env python3
"""Independent reader of property graphs (section 16zz22), Python standard library only, written from the section's text.

  python3 -I zgr.py EXPORT OUTDIR          decode every generation of a full `zeros3 records export` of a graph

For each generation: every schema, vertex, edge, way in, place, key and large value is decoded from the bytes, coded again from its values alone and
compared; ends, labels, rules of types, requirements and the counts and IDs of the root's note are checked against the whole; nothing else may be in
the map. Then the graph's text (`zeros3 graph export`) is made from what was decoded, as OUTDIR/GENERATION.jsonl, with its SHA-256: it has to be the
same bytes. Files, roots and nodes are read by DF236's zrx_read.py, rows by DF244's ztr.py, both independent of the engine too.
"""
import hashlib, json, math, os, struct, sys, types, datetime, base64

def module(name, *path):
    m = types.ModuleType(name); f = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "..", *path); m.__file__ = f
    exec(open(f).read().rsplit("\nmain()", 1)[0].replace('if __name__ == "__main__":', "if False:"), m.__dict__); return m
zrx, ztr = module("zrx_read", "DF236", "code", "zrx_read.py"), module("ztr", "DF244", "code", "ztr.py")
MISSING = ztr.MISSING

def need(ok, why):
    if not ok: sys.exit("zgr: " + why)

def num(n):
    b = n.to_bytes((n.bit_length() + 7) // 8, "big"); return bytes([0x20 + len(b)]) + b
def nums(b, count=None):
    out, i = [], 0
    while i < len(b):
        n = b[i] - 0x20; need(0 <= n <= 8 and i + 1 + n <= len(b) and (n == 0 or b[i + 1]), "a number in a key"); out.append(int.from_bytes(b[i + 1:i + 1 + n], "big")); i += 1 + n
    need(count is None or len(out) == count, "numbers of a key"); return out

def text(s):  # as Go's encoding/json writes strings
    return json.dumps(s, ensure_ascii=False).replace("&", "\\u0026").replace("<", "\\u003c").replace(">", "\\u003e").replace("\u2028", "\\u2028").replace("\u2029", "\\u2029").replace("\x7f", "\x7f")

def shortest(v, single):
    if v != v: return '"NaN"'
    if math.isinf(v): return '"Infinity"' if v > 0 else '"-Infinity"'
    s = repr(v)
    if single:  # the shortest decimal that is this float32
        for p in range(1, 10):
            s = "%.*g" % (p, v)
            if struct.unpack("<f", struct.pack("<f", float(s)))[0] == v: break
        s = repr(float(s))
    import decimal
    sign, digits, exp = decimal.Decimal(s).as_tuple(); digits = list(digits)
    while len(digits) > 1 and digits[-1] == 0: digits.pop(); exp += 1
    a = abs(v); m = "-" if math.copysign(1, v) < 0 else ""; d = "".join(map(str, digits))
    if a == 0: return m + "0.0"
    if 1e-6 <= a < 1e21:
        if exp >= 0: return m + d + "0" * exp + ".0"
        return m + (d[:exp] if len(d) > -exp else "0") + "." + d[exp:].rjust(-exp, "0") if len(d) > -exp else m + "0." + d.rjust(-exp, "0")
    e = exp + len(d) - 1
    return m + d[0] + ("." + d[1:] if len(d) > 1 else "") + "e" + ("-" if e < 0 else "+") + "%02d" % abs(e)

def value(f, v):
    k = f["kind"]
    if v is None: return "null"
    if k == "bool": return "true" if v else "false"
    if k in ("float32", "float64"): return shortest(v, k == "float32")
    if k == "text": return text(v.decode())
    if k == "binary": return '"' + base64.b64encode(v).decode() + '"'
    if k == "timestamp":
        t = (ztr.EPOCH + datetime.timedelta(microseconds=v)).isoformat(); t = t.rstrip("0") if "." in t else t; return '"' + t + 'Z"'
    if k == "decimal":
        d = str(abs(v)).rjust(f["s"] + 1, "0"); d = d if f["s"] == 0 else d[:-f["s"]] + "." + d[-f["s"]:]; return '"' + ("-" if v < 0 else "") + d + '"'
    return str(v)

def generation(blobs, raw, out):
    need(raw[:8] == b"ZS3RECRT" and zrx.crc32c(raw[:-4]) == struct.unpack("<I", raw[-4:])[0] and raw[8:10] == b"\1\0", "root")
    root = zrx.parse_root(raw); o = 16 + 16 + 24 + 32 + 16 + 8 + 32 + 24 + 37
    note = raw[o + 2:-4].decode(); need(note.startswith("zeros3.graph/1 "), "the note is not a graph's")
    line = note.split("\n")[0]; nextv, nexte, nv, ne = map(int, line.split(" ")[1:]); need(line == "zeros3.graph/1 %d %d %d %d" % (nextv, nexte, nv, ne), "note")
    recs = []; zrx.walk(blobs, root["tree"], recs); need(len(recs) == root["records"], "records"); m = dict(recs)
    names = json.loads(m.pop(b"\0\3")); xs = ([], [])
    for side, key in ((0, "vertex_schema"), (1, "edge_schema")):
        for n in range(1, names[key] + 1): xs[side].append(ztr.schema(m.pop(b"\0" + bytes([side + 1]) + struct.pack(">I", n))))
        for x in xs[side]: need([f["name"] for f in x["kf"]] == ["_id"] and all(f["opt"] and f["def"] is MISSING for f in x["vf"]), "property schema")
    labels, ty = names["labels"], names["types"]
    def element(side, key, b):
        i, ls = 0, []
        if side == 0:
            n, i = zrx.uvarint(b, 0)
            for _ in range(n): l, i = zrx.uvarint(b, i); ls.append(l)
            need(ls == sorted(set(ls)) and all(1 <= l <= len(labels) for l in ls), "labels")
        n, i = zrx.uvarint(b, i); name = b[i:i + n - 1].decode() if n else ""; i += max(n - 1, 0); need(n != 1, "an empty key")
        row = b[i:]; w = xs[side][zrx.uvarint(row, 0)[0] - 1]; vals = ztr.row_values(w, row)
        for f, v in list(vals.items()):
            if isinstance(v, ztr.Large):
                vals[f] = m.pop(b"\x20" + struct.pack(">I", f) + key); need(len(vals[f]) == v.size and hashlib.sha256(vals[f]).digest() == v.sha, "large value")
        again, _ = ztr.row_bytes(w, vals); head = (ztr.uv(len(ls)) + b"".join(map(ztr.uv, ls)) if side == 0 else b"") + (ztr.uv(len(name.encode()) + 1) + name.encode() if name else b"\0")
        need(head + again == b, "a record is not canonical: %r" % key); now = {f["id"]: vals.get(f["id"], MISSING) for f in xs[side][-1]["vf"]}
        for r in [r for l in ls for r in labels[l - 1].get("requires", [])]: need(now[r] is not MISSING, "a label's requirement")
        return ls, name, now
    def props(side, now):
        l = [text(f["name"]) + ":" + value(f, now[f["id"]]) for f in xs[side][-1]["vf"] if now[f["id"]] is not MISSING]
        return ',"properties":{' + ",".join(l) + "}" if l else ""
    def prop(f, g): return {k: v for k, v in (("name", f["name"]), ("type", f["kind"] if f["kind"] != "decimal" else "decimal(%d,%d)" % (f["p"], f["s"])), ("nullable", f["null"] or None)) if v is not None}
    byid = [{f["id"]: f["name"] for f in xs[s][-1]["fields"]} for s in (0, 1)]
    lab = [{"name": l["name"], **({"requires": [byid[0][r] for r in l["requires"]]} if "requires" in l else {})} for l in labels]
    types_ = []
    for t in ty:
        d = dict(t)
        for k in ("from", "to"):
            if k in d: d[k] = [labels[n - 1]["name"] for n in d[k]]
        if "requires" in d: d["requires"] = [byid[1][r] for r in d["requires"]]
        types_.append(d)
    head = {"graph": 1, "vertex_properties": [prop(f, 0) for f in xs[0][-1]["vf"]], "labels": lab, "edge_properties": [prop(f, 0) for f in xs[1][-1]["vf"]], "types": types_}
    h = hashlib.sha256(); w = open(out, "wb")
    def put(s): b = s.encode() + b"\n"; h.update(b); w.write(b)
    def js(x):
        if isinstance(x, dict): return "{" + ",".join(text(k) + ":" + js(v) for k, v in x.items()) + "}"
        if isinstance(x, list): return "[" + ",".join(map(js, x)) + "]"
        return text(x) if isinstance(x, str) else json.dumps(x)
    put(js(head)); verts, vcount, ecount, pairs = {}, 0, 0, set()
    for k, b in recs:
        if k[:1] != b"\x10": continue
        (i,) = nums(k[1:], 1); del m[k]; ls, name, now = element(0, k, b); verts[i] = ls; vcount += 1; need(i < nextv, "a vertex ID")
        for l in ls: need(m.pop(b"\x70" + num(l) + num(i), None) == b"", "a label's list")
        if name: need(m.pop(b"\x60" + name.encode(), None) == num(i), "a vertex key")
        put('{"vertex":{"id":%d%s%s%s}}' % (i, ',"key":' + text(name) if name else "", ',"labels":' + js([labels[l - 1]["name"] for l in ls]) if ls else "", props(0, now)))
    for k, b in recs:
        if k[:1] != b"\x30": continue
        a, t, z, i = nums(k[1:], 4); del m[k]; _, name, now = element(1, k, b); ecount += 1; need(i < nexte and 1 <= t <= len(ty), "an edge"); T = ty[t - 1]
        need(a in verts and z in verts, "edge %d ends nowhere" % i); need(not (T.get("no_loops") and a == z), "a loop")
        for end, want in ((a, T.get("from")), (z, T.get("to"))): need(not want or set(want) & set(verts[end]), "labels of an end")
        for r in T.get("requires", []): need(now[r] is not MISSING, "a type's requirement")
        if T.get("unique"):
            p = (t, min(a, z), max(a, z)) if T.get("undirected") else (t, a, z); need(p not in pairs, "two edges of a unique type"); pairs.add(p)
        need(m.pop(b"\x40" + num(z) + num(t) + num(a) + num(i), None) == b"", "the way in"); need(m.pop(b"\x50" + num(i), None) == num(a) + num(t) + num(z), "the place")
        if name: need(m.pop(b"\x61" + name.encode(), None) == num(i), "an edge key")
        put('{"edge":{"id":%d%s,"type":%s,"from":%d,"to":%d%s}}' % (i, ',"key":' + text(name) if name else "", text(T["name"]), a, z, props(1, now)))
    need(not m, "records that are no part of the graph: %r" % list(m)[:3]); need((vcount, ecount) == (nv, ne), "counts of the note")
    w.write(('{"end":{"vertices":%d,"edges":%d,"sha256":"%s"}}\n' % (nv, ne, h.hexdigest())).encode()); w.close()
    print(root["gen"], nv, ne, h.hexdigest())

head, blobs, roots = zrx.read_file(sys.argv[1]); need(not head.get("base"), "a full export is needed")
os.makedirs(sys.argv[2], exist_ok=True)
for r in roots: generation(blobs, r, os.path.join(sys.argv[2], "%d.jsonl" % zrx.parse_root(r)["gen"]))
