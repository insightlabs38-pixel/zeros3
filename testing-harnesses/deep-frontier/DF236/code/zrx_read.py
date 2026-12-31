#!/usr/bin/env python3
"""Independent reader of a DF236 record-collection export file (zeros3 records export), Python standard library only.

It checks the file (every entry's SHA-256, the trailing digest, each root's CRC32C and fixed fields) and then decodes every
generation it holds from the bytes alone: walks the ZRN1 node tree, takes inline values and reassembles chunked ones (each
chunk's and the value's SHA-256, the size), checks key order and the root's counts, and prints per generation:
    <generation> <records> <key bytes> <value bytes> <sha256 of the records>
where the records digest is SHA-256 over, in key order, u32 key length | key | u64 value length | value (little-endian).
A full export (no base) is needed: an incremental file does not hold the nodes its base names.
Usage: python3 -I zrx_read.py FILE
"""
import hashlib, json, struct, sys

def crc32c_table():
    t = []
    for i in range(256):
        c = i
        for _ in range(8):
            c = (c >> 1) ^ 0x82F63B78 if c & 1 else c >> 1
        t.append(c)
    return t
T = crc32c_table()

def crc32c(b):
    c = 0xFFFFFFFF
    for x in b:
        c = T[(c ^ x) & 0xFF] ^ (c >> 8)
    return c ^ 0xFFFFFFFF

def uvarint(b, i):
    x = s = 0
    while True:
        c = b[i]; i += 1
        x |= (c & 0x7F) << s
        if c < 0x80:
            return x, i
        s += 7

def fail(why):
    sys.exit("zrx_read: " + why)

def read_file(path):
    data = open(path, "rb").read()
    magic = b"ZS3RECX1\n"
    if not data.startswith(magic):
        fail("magic")
    nl = data.index(b"\n", len(magic))
    head = json.loads(data[len(magic):nl])
    i, blobs, roots = nl + 1, {}, []
    while True:
        if data[i:i + 8] == b"ZS3RECXE":
            if hashlib.sha256(data[:i + 8]).digest() != data[i + 8:] or len(data) != i + 40:
                fail("trailing digest")
            break
        kind, n = data[i], struct.unpack_from("<I", data, i + 1)[0]
        dig, body = data[i + 5:i + 37], data[i + 37:i + 37 + n]
        i += 37 + n
        if hashlib.sha256(body).digest() != dig:
            fail("entry digest")
        if kind in (1, 2):
            blobs[dig] = body
        elif kind == 3:
            roots.append(body)
        else:
            fail("entry kind")
    return head, blobs, roots

def parse_root(b):
    if b[:8] != b"ZS3RECRT" or crc32c(b[:-4]) != struct.unpack_from("<I", b, len(b) - 4)[0]:
        fail("root header or CRC32C")
    o = 16
    uid = b[o:o + 16].hex(); o += 16
    gen, created, parent = struct.unpack_from("<QqQ", b, o); o += 24 + 32
    o += 16 + 8 + 32  # origin
    recs, kbytes, vbytes = struct.unpack_from("<QQQ", b, o); o += 24
    tree = (b[o:o + 32], struct.unpack_from("<I", b, o + 32)[0], b[o + 36]); o += 37
    note = struct.unpack_from("<H", b, o)[0]
    if o + 2 + note + 4 != len(b):
        fail("root length")
    return dict(id=uid, gen=gen, parent=parent, records=recs, key_bytes=kbytes, value_bytes=vbytes, tree=tree)

def walk(blobs, ref, out):
    dig, n, level = ref
    b = blobs.get(dig)
    if b is None or len(b) != n:
        fail("node missing (an incremental export?)")
    if b[:4] != b"ZRN1" or b[4] != level or b[5:8] != b"\0\0\0":
        fail("node header")
    count = struct.unpack_from("<I", b, 8)[0]
    i, prev = 12, b""
    for _ in range(count):
        s, i = uvarint(b, i)
        f, i = uvarint(b, i)
        key = prev[:s] + b[i:i + f]; i += f
        if key <= prev:
            fail("key order")
        prev = key
        if level > 0:
            kid = (b[i:i + 32],) ; i += 32
            kn, i = uvarint(b, i)
            walk(blobs, (kid[0], kn, level - 1), out)
        else:
            vl, i = uvarint(b, i)
            v = b[i:i + vl - 1]; i += vl - 1
            out.append((key, value(blobs, v)))
    if i != len(b):
        fail("trailing node bytes")

def value(blobs, v):
    if v[0] == 0:
        if len(v) - 1 > 1024:
            fail("inline value too long")
        return v[1:]
    if v[0] != 1:
        fail("value form")
    sha = v[1:33]
    size, i = uvarint(v, 33)
    nc, i = uvarint(v, i)
    parts = []
    for _ in range(nc):
        cs = v[i:i + 32]; i += 32
        cn, i = uvarint(v, i)
        c = blobs.get(cs)
        if c is None or len(c) != cn:
            fail("chunk missing")
        parts.append(c)
    val = b"".join(parts)
    if len(val) != size or size <= 1024 or hashlib.sha256(val).digest() != sha or i != len(v):
        fail("chunked value")
    return val

def main():
    head, blobs, roots = read_file(sys.argv[1])
    if head.get("base"):
        fail("an incremental export: give a full one")
    gens = []
    for raw in roots:
        r = parse_root(raw)
        recs = []
        if r["tree"][1]:
            walk(blobs, r["tree"], recs)
        h = hashlib.sha256()
        kb = vb = 0
        for k, v in recs:
            h.update(struct.pack("<I", len(k)) + k + struct.pack("<Q", len(v)) + v)
            kb += len(k); vb += len(v)
        if (len(recs), kb, vb) != (r["records"], r["key_bytes"], r["value_bytes"]):
            fail("root counts")
        gens.append(r["gen"])
        print(r["gen"], len(recs), kb, vb, h.hexdigest())
    if gens != head["generations"]:
        fail("generations differ from the head")

main()
