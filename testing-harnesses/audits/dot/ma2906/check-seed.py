#!/usr/bin/env python3
"""Read-only independent receipt for canonical test-produced DF91 group files."""
import hashlib
import json
from pathlib import Path
import struct
import sys

table = []
for n in range(256):
    r = n
    for _ in range(8):
        r = (r >> 1) ^ (0x82F63B78 if r & 1 else 0)
    table.append(r)

def crc32c(data):
    crc = 0xFFFFFFFF
    for v in data:
        crc = table[(crc ^ v) & 255] ^ (crc >> 8)
    return crc ^ 0xFFFFFFFF

def varint(b, pos):
    v = 0
    for i in range(10):
        x = b[pos + i]
        v |= (x & 127) << (7 * i)
        if x < 128:
            return v, pos + i + 1
    raise AssertionError("non-canonical fixture varint")

groups = []
last = {}
for p in sorted(Path(sys.argv[1]).glob("*.zrg")):
    seq = int(p.stem, 16)
    b = p.read_bytes()
    assert b[:8] == b"ZRG1\1\0\0\0" and struct.unpack_from("<Q", b, 8)[0] == seq
    sealed = b.endswith(b"ZRGE")
    end_frames = struct.unpack_from("<Q", b, len(b)-12)[0] if sealed else len(b)
    i = 16
    rows = []
    while i < len(b) - (12 if sealed else 0):
        assert b[i:i+4] == b"ZRF1"
        kind = b[i+4]
        n = struct.unpack_from("<I", b, i+5)[0]
        assert crc32c(memoryview(b)[i+4:i+9+n]) == struct.unpack_from("<I", b, i+9+n)[0]
        payload = b[i+9:i+9+n]
        if kind == 3:
            assert sealed and i == end_frames and i+13+n == len(b)-12
            count, pos = varint(payload, 0)
            assert count == len(rows)
            for k, sha, off, ln in rows:
                assert payload[pos] == k and payload[pos+1:pos+33] == sha
                q, pos = varint(payload, pos+33)
                z, pos = varint(payload, pos)
                assert q == off and z == ln
            assert pos == len(payload)
        else:
            assert kind in (1, 2)
            sha = payload[7:39] if kind == 1 else payload[:32]
            assert len(sha) == 32
            rows.append((kind, sha, i, 13+n))
            last[sha] = (seq, i)
        i += 13+n
    assert i == len(b) - (12 if sealed else 0)
    assert sum(r[3] for r in rows) == end_frames - 16
    groups.append((seq, p, hashlib.sha256(b).hexdigest(), len(b), end_frames, sealed, rows))

out = []
for seq, p, digest, size, end, sealed, rows in groups:
    live = sum(n for _, sha, off, n in rows if last[sha] == (seq, off))
    body = end - 16
    tombs = sum(k == 2 for k, *_ in rows)
    # Current g.end includes the index trailer for a clean sealed open.
    eligible = sealed and live * 4 < (size - 16) * 3
    out.append(dict(seq=seq,name=p.name,sha256=digest,sealed=sealed,rows=len(rows),
                    live=live,frame_bytes=body,footer=size-end,tombs=tombs,
                    threshold_eligible=eligible,spotless=live==body and tombs==0))
assert len(out) == 3 and len(last) == 24000
assert sum(x["spotless"] and x["threshold_eligible"] for x in out) == 2
print(json.dumps(out,indent=2))
