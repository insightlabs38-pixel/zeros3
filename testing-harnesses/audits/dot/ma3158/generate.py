#!/usr/bin/env python3
from pathlib import Path
import sys

p=Path(sys.argv[1]);s=p.read_text()
a=s.index("func verifyPackFileSeed(")
b=s.index("// verifyPackExact gates",a)
v=s[a:b]
v=v.replace("func verifyPackFileSeed(","func ma3158Verify(",1)
assert v.count("seed bool)")==1
v=v.replace("seed bool)","seed bool, supplied func(*packFile) io.ReaderAt)",1)
n='''	dicts := fileDictFunc(f, entries)
	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), scanBufSize(info.size, 1<<20))'''
c='''	var seq io.Reader = f
	var at io.ReaderAt = f
	if supplied != nil && !seed {
		if overlay := supplied(f); overlay != nil {
			seq = io.NewSectionReader(overlay, 0, info.size)
			at = overlay
		}
	}
	dicts := fileDictFunc(at, entries)
	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(seq, info.size-packFooterSize), body), scanBufSize(info.size, 1<<20))'''
assert v.count(n)==1
v=v.replace(n,c,1)
Path(sys.argv[2]).write_text('package main\nimport ("bufio";"bytes";"crypto/sha256";"encoding/hex";"errors";"fmt";"io")\n'+v)
original=Path(sys.argv[3]).read_text()
a=original.index("func TestMA3147SignedBundleTransport(")
b=original.index("\n\tcount := 0",a)
prefix=original[a:b].replace("TestMA3147SignedBundleTransport(","TestMA3158RealVerification(").replace('backend, "ma3147"','backend, "ma3158"')
src=Path(sys.argv[4]).read_text()
Path(sys.argv[5]).write_text(src.replace("/* OWNED FIXTURE SETUP */",prefix+"\n"))
