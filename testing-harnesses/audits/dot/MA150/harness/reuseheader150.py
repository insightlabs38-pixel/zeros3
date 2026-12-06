#!/usr/bin/env python3
"""Reuse one lazy header buffer; never narrow or eliminate a source read."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
s=src.read_text()
start=s.index('func buildRemoteReadIndex(')
end=s.index('// parseRemoteReadIndex',start)
body=s[start:end]
a='	align := (-objectOffset) & int64(bs-1) // pack offsets on the object'
assert body.count(a)==1
p=body.index('\n',body.index(a))
body=body[:p]+'\n\tvar bh []byte // ReaderAt does not retain its immediate scratch.'+body[p:]
assert body.count('var bh [packBlockHeader]byte')==2
body=body.replace('var bh [packBlockHeader]byte','if bh == nil {\n\t\t\t\tbh = make([]byte, packBlockHeader)\n\t\t\t}')
body=body.replace('f.ReadAt(bh[:], int64(e.off))','f.ReadAt(bh, int64(e.off))')
if sys.argv[3]=='lab':
    dst.write_text('''package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"slices"
)

'''+body.replace('func buildRemoteReadIndex(', 'func buildSidecar150reuseHeader('))
elif sys.argv[3]=='prod':
    dst.write_text(s[:start]+body+s[end:])
else:
    raise ValueError(sys.argv[3])
