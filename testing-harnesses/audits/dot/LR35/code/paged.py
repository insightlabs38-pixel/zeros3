#!/usr/bin/env python3
"""Exploratory sparse backing; no change to anchor address or probe order."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type dwDcoreIndex struct")
b=s.index("\ntype dwDcoreCandidate struct",a)
z=s[a:b]
assert z.count("x.table = make([]uint64, 1<<tbits)")==1
z=z.replace("x.table = make([]uint64, 1<<tbits)",'''if tbits >= 16 && dwDcoreSmallPeriod(bases) {
		x.pages = make([]*[512]uint64, (1<<tbits)/512)
	} else {
		x.table = make([]uint64, 1<<tbits)
	}''')
z=z.replace("\ttable  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty","\ttable  []uint64 // tag<<posBits | (virtual offset + 1); 0 = empty\n\tpages []*[512]uint64\n\tpageUsed int")
assert z.count("x.table[m>>x.tshift]")==1
z=z.replace("x.table[m>>x.tshift]","x.anchorSlot(m>>x.tshift)")
assert z.count("e := x.table[slot]")==2
z=z.replace("e := x.table[slot]","e := x.anchorSlot(slot)")
z=z.replace("x.table[slot] = tag<<dwDcore_posBits | uint64(voff+1)","x.placeAnchor(slot,tag<<dwDcore_posBits | uint64(voff+1))")
z=z.replace("len(t) >= w && len(x.table) > 0","len(t) >= w && (len(x.table) > 0 || len(x.pages) > 0)")
p=z.index("\n// layout assigns virtual starts")
z=z[:p]+'''
// Only try sparse geometry for long bases with an actually verified short
// period. Select a single prefix witness, then check it once over all bytes.
func dwDcoreSmallPeriod(bases [][]byte) bool {
	if len(bases)==0{return false}
	for _, b:= range bases{
		if len(b)<4096{return false}
		head:=b[:512]
		p:=1
		for ;p<=128;p++{
			if bytes.Equal(head[p:],head[:len(head)-p]){break}
		}
		if p>128||!bytes.Equal(b[p:],b[:len(b)-p]){return false}
	}
	return true
}
func (x *dwDcoreIndex) anchorSlot(slot uint64) uint64{
	if len(x.pages)==0{return x.table[slot]}
	p:=x.pages[slot>>9]
	if p==nil{return 0}
	return p[slot&511]
}
func (x *dwDcoreIndex) placeAnchor(slot,word uint64){
	if len(x.pages)==0{x.table[slot]=word;return}
	j:=slot>>9
	p:=x.pages[j]
	if p==nil{p=new([512]uint64);x.pages[j]=p;x.pageUsed++}
	p[slot&511]=word
}
func (x *dwDcoreIndex) footprint() int64{
	return int64(cap(x.table))*8+int64(cap(x.pages))*int64(bits.UintSize/8)+int64(x.pageUsed)*4096
}
'''+z[p:]
s=s[:a]+z+s[b:]
assert s.count("e.cost = int64(len(x.table))*8 + int64(cap(b))")==1
s=s.replace("e.cost = int64(len(x.table))*8 + int64(cap(b))","e.cost = x.footprint() + int64(cap(b))")
Path(sys.argv[2]).write_text(s)
