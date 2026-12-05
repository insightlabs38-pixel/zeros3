#!/usr/bin/env python3
from pathlib import Path
import sys
src=Path(sys.argv[1]).read_text()
m="func (h *hcBrotliz3_huff) build(lens []uint8) bool {"
i=src.index(m);j=src.index("\n}\n",i)+3
part=src[i:j]
part=part.replace("nz, last := 0, 0","nz, last, maxLen := 0, 0, uint8(0)")
part=part.replace("h.count[l]++", "h.count[l]++\n\t\t\tmaxLen = max(maxLen, l)",1)
before="\tvar offs [17]uint16"
assert part.count(before)==1
short='''    if maxLen <= 8 {
        // All codes terminate in the root lookup. Construct canonical codes in
        // symbol order using only one starting code per length.
        h.sorted = nil
        h.root = [256]uint16{}
        var codes [9]uint32
        for l:=1;l<=int(maxLen);l++ { codes[l]=(codes[l-1]+uint32(h.count[l-1]))<<1 }
        for s,l:=range lens{
            if l==0 {continue}
            r:=bits.Reverse32(codes[l])>>(32-l)
            codes[l]++
            for x:=r;x<256;x+=1<<l {h.root[x]=uint16(l)<<10|uint16(s)}
        }
        return true
    }
'''
part=part.replace(before,short+before)
if sys.argv[3]=="test":
 Path(sys.argv[2]).write_text('package main\nimport "math/bits"\n'+part.replace(') build(',') ma80ShortBuild(',1))
else:
 Path(sys.argv[2]).write_text(src[:i]+part+src[j:])
