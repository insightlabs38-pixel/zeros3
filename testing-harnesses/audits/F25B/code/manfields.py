#!/usr/bin/env python3
"""manfields.py DIR...: field analysis of ZMF2 manifest records (TestF25BMeta dumps). Per family: mean record bytes,
bytes in the text fields (manifest UUID, version ID, content type, ETag, created-at) and a compact re-encoding of
those fields only (16-byte binary UUID, version ID as a flag when equal to the UUID, content type as a 1-byte
interned id, a 32-hex ETag as 16 bytes, created-at as 8 bytes). Everything else (header, digests, chunk rows,
trailer) is kept as is. An estimate of one format choice, not a bound."""
import sys, os, re
def uv(b, i):
    x = s = 0
    while True:
        c = b[i]; i += 1; x |= (c & 0x7f) << s; s += 7
        if c < 0x80: return x, i
for d in sys.argv[1:]:
    n = tot = txt = comp = 0
    for fn in sorted(os.listdir(d)):
        b = open(os.path.join(d, fn), "rb").read(); assert b[:4] == b"ZMF2"
        i = 16; fields = []
        for _ in range(5):
            l, j = uv(b, i); fields.append(b[j:j + l]); i = j + l
        uid, ver, ct, etag, ts = fields
        assert re.fullmatch(rb"[0-9a-f-]{36}", uid) and ts[:2] == b"20", (fn, fields)
        t = i - 16
        c = 17 + (1 if ver == uid else 1 + len(ver)) + 1 + (17 if re.fullmatch(rb"[0-9a-f]{32}", etag) else 1 + len(etag)) + 8
        n += 1; tot += len(b); txt += t; comp += c
    print(f"F25BMAN\tfam={os.path.basename(d)}\tmanifests={n}\tmean_bytes={tot/n:.0f}\ttext_fields={txt/n:.0f}\tcompact_fields={comp/n:.0f}\tsaving_per_manifest={(txt-comp)/n:.0f}\tsaving_share={(txt-comp)/tot:.1%}")
