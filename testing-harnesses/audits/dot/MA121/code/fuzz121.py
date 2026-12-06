#!/usr/bin/env python3
import pathlib,sys
src,ref,test,out=map(pathlib.Path,sys.argv[1:])
s=src.read_text()
a=s.index('const (\n\trepCLBlobOpaque byte = iota')
b=s.index('// SniffKind picks',a)
s=s[a:b]
s=s[:s.rfind('// Port source:')]
o=ref.read_text()
o=o[o.index('type repCLsigpStock121 struct'):o.index('func repCLderiveMarksAtStock121')]
t=test.read_text()
t=t[:t.index('func context121')]
t=t.replace('\n\t"fmt"','').replace('\n\t"path/filepath"','')
out.mkdir(parents=True,exist_ok=True)
(out/'small.go').write_text('package main\n\n'+s+o)
(out/'small_test.go').write_text(t)
