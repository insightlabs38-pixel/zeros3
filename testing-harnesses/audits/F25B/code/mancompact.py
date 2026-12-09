#!/usr/bin/env python3
"""mancompact.py IN OUT: rewrite each ZMF2 manifest dump with the compact text fields of manfields.py (a lab
stand-in for a hypothetical ZMF3: same header, digests, chunk rows and trailer; never decoded by the engine)."""
import sys, os, re, uuid, datetime, struct
def uv(b, i):
    x = s = 0
    while True:
        c = b[i]; i += 1; x |= (c & 0x7f) << s; s += 7
        if c < 0x80: return x, i
CT = {}
os.makedirs(sys.argv[2], exist_ok=True)
for fn in sorted(os.listdir(sys.argv[1])):
    b = open(os.path.join(sys.argv[1], fn), "rb").read(); i = 16; f = []
    for _ in range(5):
        l, j = uv(b, i); f.append(b[j:j + l]); i = j + l
    uid, ver, ct, etag, ts = f
    out = bytearray(b[:16]) + uuid.UUID(uid.decode()).bytes
    out += b"\x00" if ver == uid else bytes([len(ver)]) + ver
    out += bytes([CT.setdefault(ct, len(CT))])
    out += bytes.fromhex(etag.decode()) if re.fullmatch(rb"[0-9a-f]{32}", etag) else bytes([len(etag)]) + etag
    t = datetime.datetime.fromisoformat(ts.decode().replace("Z", "+00:00"))
    out += struct.pack("<q", int(t.timestamp() * 1e9))
    out += b[i:]
    open(os.path.join(sys.argv[2], fn), "wb").write(out)
