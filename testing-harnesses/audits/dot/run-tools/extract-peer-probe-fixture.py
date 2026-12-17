#!/usr/bin/env python3
"""Build a minimal, pinned signed peer fixture for exploratory probes only.

This does not contain TestMain, authority/recovery hooks or the owner test
suite and cannot be used in place of producer qualification.
"""
import argparse
import hashlib
from pathlib import Path

p=argparse.ArgumentParser(description=__doc__)
p.add_argument("test_source",type=Path)
p.add_argument("fixture",type=Path)
a=p.parse_args()
raw=a.test_source.read_bytes()
obj=hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()
if obj!="6ac794a9bc1ffbf0847a187c32a3e597e25ca8ea":
    raise SystemExit("peer test source does not match the pinned DF123/124 owner")
s=raw.decode("utf-8")
out=["package main","import (\"math/rand\";\"net/http/httptest\";\"testing\")"]
for name in ("mustOK","genRandomBytes","newSyncTestServer","newSnapshotTestServer"):
    needle=f"\nfunc {name}("
    assert s.count(needle)==1
    i=s.index(needle)+1
    j=s.index("\n}",i)+2
    out.append(s[i:j])
a.fixture.write_text("\n\n".join(out)+"\n")
