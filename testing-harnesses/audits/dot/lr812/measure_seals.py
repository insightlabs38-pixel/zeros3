#!/usr/bin/env python3
"""Size projection only; no persisted-writing implementation."""
import argparse
import hashlib
import json
import pathlib
import struct
import zlib

HDR = 16
OV = 13
TR = 12


def uint(data, p):
    out = 0
    for i in range(10):
        b = data[p]
        p += 1
        if i == 9 and b > 1:
            raise ValueError("bad uint")
        out |= (b & 127) << (7*i)
        if b < 128:
            return out, p
    raise ValueError("bad uint")


def uv(n):
    b = bytearray()
    while n >= 128:
        b.append((n & 127) | 128)
        n >>= 7
    b.append(n)
    return bytes(b)


def crc_table():
    def row(i):
        for _ in range(8):
            i = (i >> 1) ^ (0x82F63B78 if i & 1 else 0)
        return i
    return [row(i) for i in range(256)]


TABLE = crc_table()


def frame(d, o):
    assert d[o:o+4] == b"ZRF1"
    kind, n = struct.unpack_from("<BI", d, o+4)
    p = d[o+9:o+9+n]
    assert len(p) == n
    crc = 0xffffffff
    for b in d[o+4:o+9+n]:
        crc = (crc >> 8) ^ TABLE[(crc ^ b) & 255]
    assert crc ^ 0xffffffff == struct.unpack_from("<I", d, o+9+n)[0]
    return kind, p, n+OV


def records(p):
    count, pos = uint(p, 0)
    out = []
    for _ in range(count):
        kind, key = p[pos], p[pos+1:pos+33]
        off, pos = uint(p, pos+33)
        n, pos = uint(p, pos)
        out.append((kind, key, off, n))
    assert pos == len(p)
    return out


def packed(rows):
    return uv(len(rows)) + b"".join(key + uv((n << 1) | (kind-1))
                                  for kind, key, _, n in rows)


def restore(p):
    count, pos = uint(p, 0)
    out, off = [], HDR
    for _ in range(count):
        key = p[pos:pos+32]
        nk, pos = uint(p, pos+32)
        n = nk >> 1
        out.append(((nk & 1)+1, key, off, n))
        off += n
    assert pos == len(p)
    return out


def charge(n):
    return (n + 4095)//4096*4096


def one(path):
    d = path.read_bytes()
    assert d[:4] == b"ZRG1"
    out = dict(group=path.name, sha256=hashlib.sha256(d).hexdigest(),
               file=len(d), sealed=False, alloc_4k=charge(len(d)),
               observed_stat_bytes=path.stat().st_blocks*512)
    if d[-4:] != b"ZRGE":
        return out
    off, = struct.unpack_from("<Q", d, len(d)-TR)
    kind, p, n = frame(d, off)
    assert kind == 3 and off+n+TR == len(d)
    rows = records(p)
    contiguous = True
    end = HDR
    for k, key, at, length in rows:
        assert at >= end
        contiguous &= at == end
        end = at + length
        kk, body, actual = frame(d, at)
        assert k == kk and length == actual
        if k == 1:
            assert len(body) >= 39
            assert body[7:39] == key
        else:
            assert k == 2 and body[:32] == key
    contiguous &= end == off
    # Tag is a charged hypothetical discriminator; no claim old binary reads it.
    explicit = (uv(len(rows)) + b"".join(bytes([k])+key+uv(n)
                for k, key, _, n in rows))
    pack = packed(rows)
    if contiguous:
        assert restore(pack) == rows
    cmp = zlib.compress(p, 6)
    assert zlib.decompress(cmp) == p
    saved = {
        "implicit": max(0, len(p)-len(explicit)-1) if contiguous else 0,
        "implicit_packed": max(0, len(p)-len(pack)-1) if contiguous else 0,
        "zlib6": max(0, len(p)-len(cmp)-1),
    }
    return out | dict(sealed=True, seal_payload=len(p), rows=len(rows),
        contiguous=contiguous, saved=saved,
        projected_4k_saved={k:charge(len(d))-charge(len(d)-v) for k,v in saved.items()})


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("sources", nargs="+", metavar="LABEL=DIR")
    args = ap.parse_args()
    report = {}
    for s in args.sources:
        label, directory = s.split("=",1)
        files = sorted(pathlib.Path(directory).glob("*.zrg"))
        assert files, directory
        rows = [one(p) for p in files]
        total = sum(r["file"] for r in rows)
        report[label] = dict(groups=len(rows), sealed=sum(r["sealed"] for r in rows),
            contiguous=sum(r.get("contiguous",False) for r in rows),
            total=total, payload=sum(r.get("seal_payload",0) for r in rows),
            file_4k=sum(r["alloc_4k"] for r in rows),
            observed_stat_bytes=sum(r["observed_stat_bytes"] for r in rows), individual=rows,
            saved={k:sum(r.get("saved",{}).get(k,0) for r in rows)
                   for k in ("implicit","implicit_packed","zlib6")},
            projected_4k_saved={k:sum(r.get("projected_4k_saved",{}).get(k,0) for r in rows)
                              for k in ("implicit","implicit_packed","zlib6")})
    print(json.dumps(report,indent=2,sort_keys=True))


if __name__ == "__main__":
    main()
