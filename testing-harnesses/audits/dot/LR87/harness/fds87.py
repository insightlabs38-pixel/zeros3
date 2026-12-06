#!/usr/bin/env python3
"""Lab-only bounded FIFO/LRU readers. Default capacity 1 remains incumbent."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("type packHandles struct {");b=s.index("\n// readPackedH",a)
old=s[a:b]
assert "looseProof" in old and "func (h *packHandles) open" in old
x=old.replace("type packHandles struct {",'''type lr87Slot struct {
	pack int32
	f *packFile
	stamp uint64
}

type packHandles struct {
	lr87Capacity int
	lr87FIFO bool
	lr87Clock uint64
	lr87Slots [4]lr87Slot''',1)
x=x.replace("func (h *packHandles) close() {",'''func (h *packHandles) close() {
	if h!=nil && h.lr87Capacity>1 {
		for i:=range h.lr87Slots {
			if h.lr87Slots[i].f!=nil { h.lr87Slots[i].f.Close();h.lr87Slots[i]=lr87Slot{} }
		}
		h.f,h.st=nil,nil
		return
	}''',1)
x=x.replace("func (h *packHandles) open(st *packState, pack int32) (*packFile, error) {",'''func (h *packHandles) open(st *packState, pack int32) (*packFile, error) {
	if h.lr87Capacity>1 {return h.lr87Open(st,pack)}
''',1)
x+='''
// lr87Open never holds more than capacity, even during a miss. Snapshot
// transitions and the caller's read-error hook release every cached descriptor.
func (h *packHandles) lr87Open(st *packState, pack int32) (*packFile,error) {
	if h.st!=st {h.close();h.st=st}
	h.lr87Clock++
	n:=min(h.lr87Capacity,len(h.lr87Slots))
	empty,old:=-1,0
	for i:=0;i<n;i++ {
		v:=&h.lr87Slots[i]
		if v.f==nil {
			if empty<0 {empty=i}
			continue
		}
		if v.pack==pack {
			if !h.lr87FIFO {v.stamp=h.lr87Clock}
			h.f,h.pack=v.f,pack
			return v.f,nil
		}
		if v.stamp<h.lr87Slots[old].stamp {old=i}
	}
	if empty<0 {
		empty=old
		h.lr87Slots[empty].f.Close()
		h.lr87Slots[empty]=lr87Slot{}
	}
	f,e:=openPack(st.packs[pack].path)
	if e!=nil {
		h.f=nil
		return nil,e
	}
	h.lr87Slots[empty]=lr87Slot{pack,f,h.lr87Clock}
	h.f,h.pack=f,pack
	return f,nil
}
'''
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
