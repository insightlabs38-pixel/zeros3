#!/usr/bin/env python3
"""Skip citation-only I/O in packs containing no indexable dictionary record."""
from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:3])
s=src.read_text()
start=s.index('func buildRemoteReadIndex(')
end=s.index('// parseRemoteReadIndex',start)
f=s[start:end]
a='''	cited := map[[32]byte]bool{}
	for _, e := range entries {
		if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
			var bh [packBlockHeader]byte
			if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
				return nil, err
			}
			cited[[32]byte(bh[4:36])] = true
		}
	}'''
b='''	// A citation can only select an actual dictionary record. Without
	// either dictionary codec, leave header reads to the proof/table loop.
	var cited map[[32]byte]bool
	for _, e := range entries {
		if e.codec == packCodecDict || e.codec == packCodecNativeDict {
			cited = make(map[[32]byte]bool)
			break
		}
	}
	if cited != nil {
		for _, e := range entries {
			if isBlockedCodec(e.codec) && e.stored >= packBlockHeader {
				var bh [packBlockHeader]byte
				if _, err := f.ReadAt(bh[:], int64(e.off)); err != nil {
					return nil, err
				}
				cited[[32]byte(bh[4:36])] = true
			}
		}
	}'''
assert f.count(a)==1
f=f.replace(a,b)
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

'''+f.replace('func buildRemoteReadIndex(', 'func buildSidecar150noDict('))
elif sys.argv[3]=='prod':
    dst.write_text(s[:start]+f+s[end:])
else:
    raise ValueError(sys.argv[3])
