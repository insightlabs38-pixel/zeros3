#!/usr/bin/env python3
from pathlib import Path
import sys
src,dst,mode=Path(sys.argv[1]),Path(sys.argv[2]),sys.argv[3]
s=src.read_text()
a=s.index('func (c *packCompressor) encodeNative(')
b=s.index('// trainPackDict',a)
f=s[a:b]
def arm(mode):
    assert mode in ('base','limits','single','proof','lazy','all')
    out=f
    def replace(a,b):
        nonlocal out
        assert out.count(a)==1,(mode,a)
        out=out.replace(a,b,1)
    size='''	limit := len(data) - max(1, len(data)/16)
	tbl := packBlockHeader + n*packBlockEntry
	if tbl >= limit {
		return nil, false
	}
'''
    if mode in ('limits','single','lazy','all'):
        replace(size,'')
        a='''	if len(data) == 0 || n > 0xffff {
		return nil, false
	}
'''
        replace(a,a+size)
    if mode in ('single','all'):
        replace(size,size+'''	// A rejected lone block would be stored raw plus a table, so
	// it cannot meet the existing saving threshold.
	if n == 1 && !lzrcWorthTrying(data) {
		return nil, false
	}
''')
        replace('if lzrcWorthTrying(blk) {','if n == 1 || lzrcWorthTrying(blk) {')
    if mode in ('lazy','all'):
        a='''	if c.lz == nil {
		c.lz = newLZRCEncoder()
	}
	var dsha [32]byte
	if d := c.blk; d != nil && d.model != nil {
		dsha = d.sha
		if !c.lzSet || c.lzFor != d {
			c.lz.setDict(d.data, d.model)
			c.lzFor, c.lzSet = d, true
		}
	} else if !c.lzSet || c.lzFor != nil {
		c.lz.setDict(nil, nil)
		c.lzFor, c.lzSet = nil, true
	}
'''
        replace(a,'''	d := c.blk
	if d != nil && d.model == nil {
		d = nil
	}
	var dsha [32]byte
	if d != nil {
		dsha = d.sha
	}
	ready := false
''')
        a='''			out, ok = c.lz.encodeBlock(out, blk, len(blk)-1)'''
        replace(a,'''			if !ready {
				if c.lz == nil {
					c.lz = newLZRCEncoder()
				}
				if !c.lzSet || c.lzFor != d {
					if d == nil {
						c.lz.setDict(nil, nil)
					} else {
						c.lz.setDict(d.data, d.model)
					}
					c.lzFor, c.lzSet = d, true
				}
				ready = true
			}
'''+a)
    if mode in ('proof','all'):
        a='''		} else {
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
        b='''		} else {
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
        replace(a,b)
    return out

if mode=='lab':
    i=s.index('func (c *packCompressor) encode(')
    j=s.index('func (c *packCompressor) encodeIndependent(',i)
    chooser=s[i:j]
    vs=('base','limits','single','proof','lazy','all')
    out='''package main

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

'''
    for v in vs:
        out+=arm(v).replace('encodeNative(', 'native154'+v+'(')
        q=chooser.replace('encode(data','encode154'+v+'(data')
        assert q.count('c.encodeNative(data)')==1
        out+=q.replace('c.encodeNative(data)','c.native154'+v+'(data)')
    dst.write_text(out)
else:
    dst.write_text(s[:a]+arm(mode)+s[b:])
