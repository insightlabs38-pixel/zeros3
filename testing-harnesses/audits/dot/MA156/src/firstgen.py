#!/usr/bin/env python3
import sys
from pathlib import Path
src=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
assert mode in {'framed','capped'}
x=src.index('func instrument156(')
body=src[x:]
a=body.index('cost := func(')
begin=body[:a]
defs=body[a:]
if mode=='capped':
    begin+='''const frame = packBlockHeader + packBlockEntry
	independent := make([]int,len(probe))
	pc := newPackCompressor()
	for i, b := range probe {
		p, _ := pc.encodeIndependent(b)
		independent[i] = len(p)
	}
	'''
else:
    begin+='''const frame = packBlockHeader + packBlockEntry
	'''
start=defs.index('for _, blk := range probe {')
end=defs.index('\n\t\treturn c',start)
cold='''for _, blk := range probe {
			floor := len(blk)
			limit := len(blk) - max(1,len(blk)/16) - frame
			if limit > 0 {
				if out, ok := e.encodeBlock(e.rc.out[:0], blk, limit); ok {
					floor = len(out)+frame
				}
			}
			c += int64(floor)
		}'''
warm='''for i, blk := range probe {
			floor := independent[i]
			limit := min(len(blk)-max(1,len(blk)/16), floor-1) - frame
			if limit > 0 {
				if out, ok := e.encodeBlock(e.rc.out[:0], blk, limit); ok {
					floor = len(out)+frame
				}
			}
			c += int64(floor)
		}'''
defs=defs[:start]+(warm if mode=='capped' else cold)+defs[end:]
assert defs.count('2*int64(len(d.stream))')==1
defs=defs.replace('2*int64(len(d.stream))','overhead156(d)')
s=begin+defs
s=s.replace('func instrument156(', 'func instrument'+mode+'156(')
print(s)
