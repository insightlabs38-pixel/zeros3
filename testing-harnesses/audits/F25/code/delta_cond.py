#!/usr/bin/env python3
"""delta_cond.py MANIFEST DUMPDIR: per engine delta record, the conditional cost of the same target given the same bases
under other coders: zstd-19 with the bases as a raw-content dictionary (exact, decoded and compared) and the LZMA proxy
xz(bases||target) - xz(bases) (not a decodable code). Rows F25DC: target size, engine stored, zstd_cond, xz_cond_proxy."""
import lzma, os, sys, hashlib, zstandard as zs
man, dump = sys.argv[1], sys.argv[2]
byh = {}
for l in open(man):
    f = l.rstrip("\n").split("\t")
    if len(f) >= 6: byh[f[3]] = f[5]
rd = lambda h: open(byh[h], "rb").read()
P = zs.ZstdCompressionParameters.from_level(19, window_log=27)
xzc = {}
def xz(b):
    k = hashlib.sha256(b).digest()
    if k not in xzc: xzc[k] = len(lzma.compress(b, preset=9 | lzma.PRESET_EXTREME))
    return xzc[k]
tot = [0, 0, 0, 0]
for l in open(os.path.join(dump, "index.tsv")):
    r = l.rstrip("\n").split("\t")
    if r[0] != "delta": continue
    tgt = rd(r[1]); bases = b"".join(rd(h) for h in r[12].split(","))
    d = zs.ZstdCompressionDict(bases, dict_type=zs.DICT_TYPE_RAWCONTENT)
    c = zs.ZstdCompressor(dict_data=d, compression_params=P).compress(tgt)
    assert zs.ZstdDecompressor(dict_data=d, max_window_size=1 << 27).decompressobj().decompress(c) == tgt
    xc = xz(bases + tgt) - xz(bases)
    st = int(r[4])
    print(f"F25DC\t{r[1][:12]}\t{len(tgt)}\t{st}\t{len(c)}\t{xc}\tnbases={len(r[12].split(','))}")
    for i, v in enumerate((len(tgt), st, len(c), xc)): tot[i] += v
print(f"F25DC\tTOTAL\t{tot[0]}\t{tot[1]}\t{tot[2]}\t{tot[3]}")
