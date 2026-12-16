#!/usr/bin/env python3
"""Model a client suffix bind from actual immutable PAR1 bytes; no network timings."""
import hashlib
import json
import struct
from pathlib import Path

ROOT=Path(__file__).resolve().parent.parent
CAPS=(8,4096,16384,65536,131072,262144,524288)
print("fixture object footer cap requests client_bytes extra_bytes tail_fit min_rtt_ms_vs_8B_at_100Mbps")
for stage in ("ma4110","ma4162","ma4204"):
    d=ROOT/stage
    for m in json.loads((d/"manifest.json").read_text()):
        if not m["file"].endswith(".parquet"):
            continue
        data=(d/"data"/m["file"]).read_bytes()
        assert len(data)==m["size"] and hashlib.sha256(data).hexdigest()==m["sha256"]
        assert data[:4]==data[-4:]==b"PAR1"
        n=struct.unpack("<I",data[-8:-4])[0]+8
        assert 8<n<len(data)-4
        for c in CAPS:
            first=data[-c:]
            missing=max(0,n-len(first))
            prefix=data[-n:-len(first)] if missing else b""
            assert len(prefix)==missing and (prefix+first)[-n:]==data[-n:]
            req=1+(missing>0)
            wire=len(first)+len(prefix)
            assert wire==max(n,min(len(data),c))
            # 8B suffix + body costs two serial GETs and exactly n bytes.
            extra=wire-n
            ms=f"{extra/12500:.3f}" if req==1 else "same"
            print(m["file"],len(data),n,c,req,wire,extra,not missing,ms)
