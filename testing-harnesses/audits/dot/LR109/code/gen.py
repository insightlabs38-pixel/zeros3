#!/usr/bin/env python3
"""Scratch instrumentation: return verified length from selected CAS proof."""
from pathlib import Path
import sys

s=Path(sys.argv[1]).read_text()
def edit(a,b,expected=1):
 global s
 assert s.count(a)==expected,a
 s=s.replace(a,b)
edit("s.casReadInternal(sum, skip, h, false)","s.casReadInternal(sum, skip, h, false,nil)")
edit("s.casReadInternal(sum, skip, h, true)","s.casReadInternal(sum, skip, h, true,nil)")
edit("h *packHandles, discard bool) ([]byte, error) {","h *packHandles, discard bool, gotLen *int64) ([]byte, error) {")
i=s.index("func (s *Store) casReadInternal(")
j=s.index("// readLooseScratch103",i)
f=s[i:j]
def change(a,b):
 global f
 assert f.count(a)==1,a
 f=f.replace(a,b,1)
change("var observed [32]byte","var observed [32]byte\n var looseCount int64")
change("observed, err = looseDigest145(s.chunkPath(sum), h)","observed, looseCount, err = looseDigest145(s.chunkPath(sum), h)")
change("looseData = data","looseData = data\n    if gotLen!=nil{*gotLen=looseCount}")
change("st.provePackedWindow(sum, loc, proof) {\n\t\t\t\treturn nil, nil","st.provePackedWindow(sum, loc, proof) {\n    if gotLen!=nil{*gotLen=int64(loc.logical)}\n\t\t\t\treturn nil, nil")
change("if err == nil {\n\t\t\t\treturn data, nil","if err == nil {\n    if gotLen!=nil{if data!=nil{*gotLen=int64(len(data))}else{*gotLen=int64(loc.logical)}}\n\t\t\t\treturn data, nil")
s=s[:i]+f+s[j:]
i=s.index("func looseDigest145(")
j=s.index("// casReadSpan",i)
f=s[i:j]
change("(sum [32]byte, err error)","(sum [32]byte, read int64, err error)")
f=f.replace("return sum, ", "return sum, read, ")
change("digest.Write(buf[:n])","digest.Write(buf[:n])\n   read+=int64(n)")
s=s[:i]+f+s[j:]
sys.stdout.write(s)
