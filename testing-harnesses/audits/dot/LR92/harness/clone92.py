#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
def cut(name):
    a=s.index('func (c *packCompressor) '+name+'(')
    b=s.index('\nfunc ',a)
    f=s[a:b].strip()
    # Keep only the function body, not next declaration's doc.
    final=f.rfind('\n}')
    assert final>0
    return f[:final+2]
a=cut('encode')
b=cut('encodeNative')
a=a.replace('encode(data []byte)','encodeGate92(data []byte, gate func([]byte) bool)')
assert a.count('c.encodeNative(data)')==1
a=a.replace('c.encodeNative(data)','c.encodeNativeGate92(data, gate)')
b=b.replace('encodeNative(data []byte)','encodeNativeGate92(data []byte, gate func([]byte) bool)')
assert b.count('lzrcWorthTrying(blk)')==1
b=b.replace('lzrcWorthTrying(blk)','gate(blk)')
dst.write_text('''package main

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

'''+a+'\n\n'+b+'\n')
