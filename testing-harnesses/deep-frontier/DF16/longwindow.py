#!/usr/bin/env python3
"""DF16 long-window decomposition. Separates codec strength from shared
cross-version context, and compares the cumulative-prefix LZMA estimate
(DF15 handoff.py) with actual incremental encodings.

usage: longwindow.py FIXTURE_ROOT PROG_DIR family=f1,f2,f3 ...
PROG_DIR holds <family>.<k>.prog written by TestDF16Dump (native 128 KiB
frame programs; concatenated, frame lengths in .frames.json).
Needs zstandard (reference control only; the engine never uses it).
"""
import json, lzma, sys, time, zlib
from pathlib import Path
import zstandard as zstd


def deflate(b, zdict=None):
    c = zlib.compressobj(6, zlib.DEFLATED, -15, 8, zlib.Z_DEFAULT_STRATEGY, **({"zdict": zdict} if zdict else {}))
    return len(c.compress(b) + c.flush())


def xz(b):
    f = [{"id": lzma.FILTER_LZMA2, "preset": 6, "dict_size": 64 << 20}]
    return len(lzma.compress(b, format=lzma.FORMAT_RAW, filters=f))


def zparams(n):
    wl = max(20, min(30, (n - 1).bit_length()))
    return zstd.ZstdCompressionParameters.from_level(19, window_log=wl, enable_ldm=True)


def zs(b, prefix=None):
    """zstd level 19 with a long window; prefix is a raw-content dictionary
    (zstd --patch-from): an actual, separately decodable incremental encoding."""
    n = len(b) + (len(prefix) if prefix else 0)
    kw = {"compression_params": zparams(n)}
    if prefix:
        kw["dict_data"] = zstd.ZstdCompressionDict(prefix, dict_type=zstd.DICT_TYPE_RAWCONTENT)
    out = zstd.ZstdCompressor(**kw).compress(b)
    if prefix:  # verify it really decodes from the prefix
        d = zstd.ZstdDecompressor(dict_data=kw["dict_data"], max_window_size=1 << 31)
        assert d.decompress(out, max_output_size=len(b)) == b
    return len(out)


def main():
    root, progs = Path(sys.argv[1]), Path(sys.argv[2])
    for spec in sys.argv[3:]:
        fam, names = spec.split("=")
        data = [(root / n).read_bytes() for n in names.split(",")]
        for k in range(1, len(data)):
            t0 = time.process_time()
            tgt, near = data[k], data[k - 1]
            allp = b"".join(data[:k])
            row = {"family": fam, "k": k, "bytes": len(tgt)}
            row["deflate_alone"] = deflate(tgt)
            row["xz_alone"] = xz(tgt)
            row["zstd_alone"] = zs(tgt)
            row["xz_cond_all"] = xz(allp + tgt) - xz(allp)          # DF15 handoff estimate (all earlier versions)
            row["xz_cond_near"] = xz(near + tgt) - xz(near)        # nearest base only, as native single-base XD
            row["zstd_patch_near"] = zs(tgt, near)                 # actual decodable incremental encoding
            row["zstd_patch_all"] = zs(tgt, allp)
            p = progs / f"{fam}.{k}.prog"
            if p.exists():
                prog = p.read_bytes()
                lens = json.loads((progs / f"{fam}.{k}.frames.json").read_text())
                lits = (progs / f"{fam}.{k}.lits").read_bytes()
                at, per = 0, 0
                pz, px = 0, 0
                for n in lens:
                    fr = prog[at:at + n]
                    at += n
                    per += min(len(fr), deflate(fr))
                    px += min(len(fr), xz(fr))
                    pz += min(len(fr), zs(fr))
                row.update(prog=len(prog), lits=len(lits), frames=len(lens),
                           prog_deflate_frames=per, prog_xz_frames=px, prog_zstd_frames=pz,
                           prog_deflate_one=deflate(prog), prog_xz_one=xz(prog), prog_zstd_one=zs(prog),
                           prog_zstd_patch_near=zs(prog, near),
                           prog_xz_cond_near=xz(near + prog) - xz(near),
                           lits_deflate=deflate(lits), lits_xz=xz(lits), lits_xz_cond_near=xz(near + lits) - xz(near))
            row["cpu_s"] = round(time.process_time() - t0, 1)
            print(json.dumps(row), flush=True)


if __name__ == "__main__":
    main()
