#!/usr/bin/env python3
"""Defer all native setup until the first existing gate admits a viable block."""
from pathlib import Path
import sys
src,dst,mode=Path(sys.argv[1]),Path(sys.argv[2]),sys.argv[3]
s=src.read_text()
i=s.index('func (c *packCompressor) encodeNative(')
j=s.index('// trainPackDict',i)
func=s[i:j]

def form(proof):
    f=func
    limit='''	limit := len(data) - max(1, len(data)/16)
	tbl := packBlockHeader + n*packBlockEntry
	if tbl >= limit {
		return nil, false
	}
'''
    assert f.count(limit)==1
    f=f.replace(limit,'')
    t='''	if c.lz == nil {
		c.lz = newLZRCEncoder()
	}'''
    assert f.count(t)==1
    f=f.replace(t,limit+'''	// Before the first admitted block every earlier byte can only
	// be stored raw. An all-refused or already over-limit prefix
	// needs neither a matcher, a native buffer nor block hashes.
	first := 0
	for ; first < n; first++ {
		hi := min(len(data), (first+1)*bs)
		if lzrcWorthTrying(data[first*bs:hi]) {
			break
		}
		if hi > limit-tbl {
			return nil, false
		}
	}
	if first == n {
		return nil, false
	}
'''+t)
    assert f.count("if lzrcWorthTrying(blk) {")==1
    f=f.replace("if lzrcWorthTrying(blk) {","if i == first || i > first && lzrcWorthTrying(blk) {")
    if proof:
        t='''		} else {
			out = append(out[:start], blk...)
			l = uint32(len(blk)) | packBlockRaw
		}
		e := out[packBlockHeader+i*packBlockEntry:]
		binary.LittleEndian.PutUint32(e, l)
		sum := sha256.Sum256(blk)
		copy(e[4:36], sum[:])
		if len(out) > limit {
			c.bbuf = out
			return nil, false
		}'''
        a='''		} else {
			if len(blk) > limit-start {
				c.bbuf = out[:start]
				return nil, false
			}
			out = append(out[:start], blk...)
			l = uint32(len(blk)) | packBlockRaw
		}
		if len(out) > limit {
			c.bbuf = out
			return nil, false
		}
		e := out[packBlockHeader+i*packBlockEntry:]
		binary.LittleEndian.PutUint32(e, l)
		sum := sha256.Sum256(blk)
		copy(e[4:36], sum[:])'''
        assert f.count(t)==1
        f=f.replace(t,a)
    return f

if mode=='lab':
    a=s.index('func (c *packCompressor) encode(')
    b=s.index('func (c *packCompressor) encodeIndependent(',a)
    choose=s[a:b]
    assert choose.count('c.encodeNative(data)')==1
    out='''package main

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

func init() {
	variants154 = append(variants154,
		mode154{"front", (*packCompressor).encode154front},
		mode154{"front-proof", (*packCompressor).encode154frontproof},
	)
}

'''
    for name,proof in [('front',False),('frontproof',True)]:
        out+=form(proof).replace('encodeNative(','native154'+name+'(')
        out+=choose.replace('encode(data','encode154'+name+'(data').replace('c.encodeNative(data)','c.native154'+name+'(data)')
    dst.write_text(out)
elif mode in ('front','frontproof'):
    dst.write_text(s[:i]+form(mode=='frontproof')+s[j:])
else:
    raise ValueError(mode)
