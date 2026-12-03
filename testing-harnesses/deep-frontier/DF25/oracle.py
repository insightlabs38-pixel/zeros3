import lzma, sys, os, json, subprocess, io, gzip
C = "/tmp/df25/c"
def rd(p): return open(os.path.join(C, p), "rb").read()
def dec(b):
    if b[:2] == b"\x1f\x8b": return gzip.decompress(b)
    if b[:6] == b"\xfd7zXZ\x00": return lzma.decompress(b)
    return b
fams = {
 "ts-js": ["df20/typescript-%s.js" % v for v in ["5.6.3","5.7.3","5.8.3","5.9.3"]],
 "grep-tar": ["df20/grep-%s.tar" % v for v in ["3.8","3.9","3.10","3.11"]],
 "mime-json": ["df20/mime-db-%s.json" % v for v in ["1.49.0","1.50.0","1.51.0","1.52.0"]],
 "mime-sqlite": ["sqlite/mime/v%d.db" % i for i in range(4)],
 "yq-elf": ["yq/yq-%s" % v for v in ["4.44.1","4.44.2","4.44.3","4.44.5"]],
 "ts-tgz": ["df20/wire-typescript-%s.js" % v for v in ["5.6.3","5.7.3","5.8.3","5.9.3"]],
 "grep-txz": ["df20/wire-grep-%s.tar" % v for v in ["3.8","3.9","3.10","3.11"]],
}
filt = [{"id": lzma.FILTER_LZMA2, "preset": 9 | lzma.PRESET_EXTREME, "dict_size": 192 << 20}]
for f in sys.argv[1:] or fams:
    raw = [rd(p) for p in fams[f]]; d = [dec(b) for b in raw]
    cat = lzma.compress(b"".join(d), format=lzma.FORMAT_RAW, filters=filt)
    first = lzma.compress(d[0], format=lzma.FORMAT_RAW, filters=filt)
    print(json.dumps({"family": f, "logical_wire": sum(map(len, raw)), "decoded": sum(map(len, d)), "xz_concat_decoded": len(cat), "xz_first": len(first), "wire_sum": sum(map(len, raw))}), flush=True)
