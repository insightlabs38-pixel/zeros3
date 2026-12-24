"""Walk the Parquet page chain of a file (thrift compact PageHeader) and print page starts and sizes.
Lab oracle for the engine walker; reads only headers."""
import sys, struct, json
def varint(b, i):
    s = 0; v = 0
    while True:
        x = b[i]; i += 1; v |= (x & 0x7f) << s; s += 7
        if x < 0x80: return v, i
def zz(v): return (v >> 1) ^ -(v & 1)
def skip(b, i, t):
    if t in (1, 2): return i
    if t in (3,): return i + 1
    if t in (4, 5, 6): _, i = varint(b, i); return i
    if t == 7: return i + 8
    if t == 8: n, i = varint(b, i); return i + n
    if t in (9, 10):
        h = b[i]; i += 1; n = h >> 4; et = h & 15
        if n == 15: n, i = varint(b, i)
        for _ in range(n): i = skip(b, i, et)
        return i
    if t == 12: return struct_skip(b, i)
    raise ValueError("type %d" % t)
def struct_skip(b, i):
    last = 0
    while True:
        h = b[i]; i += 1
        if h == 0: return i
        t = h & 15; d = h >> 4
        if d == 0: _, i = varint(b, i)
        else: last += d
        i = skip(b, i, t)
def page_header(b, i):
    f = {}; last = 0; start = i
    while True:
        h = b[i]; i += 1
        if h == 0: break
        t = h & 15; d = h >> 4
        if d == 0: fid, i = varint(b, i); fid = zz(fid)
        else: fid = last + d
        last = fid
        if fid in (1, 2, 3, 4) and t == 5:
            v, i = varint(b, i); f[fid] = zz(v)
        else:
            i = skip(b, i, t)
    if not (1 in f and 2 in f and 3 in f) or f[3] < 0 or f[1] not in (0, 1, 2, 3): raise ValueError("not a page header")
    return f, i
if __name__ == "__main__":
    b = open(sys.argv[1], "rb").read()
    i = 4; pages = []
    meta = 0
    while i < len(b) - 8:
        try: f, j = page_header(b, i)
        except Exception:
            try:  # inline ColumnMetaData (ColumnChunk.file_offset) between column chunks
                k = struct_skip(b, i); f, j = page_header(b, k); meta += 1; i = k
            except Exception: break
        pages.append((i, j - i, f[1], f[3])); i = j + f[3]
    flen = struct.unpack("<I", b[-8:-4])[0]
    print(json.dumps({"file": sys.argv[1], "size": len(b), "pages": len(pages), "inline_meta": meta, "chain_end": i, "footer_off": len(b) - 8 - flen,
                      "page_bytes_p50": sorted(p[3] for p in pages)[len(pages)//2] if pages else 0, "small_pages_lt_4k": sum(p[3] < 4096 for p in pages),
                      "types": {t: sum(p[2] == t for p in pages) for t in (0, 2, 3)}}))
