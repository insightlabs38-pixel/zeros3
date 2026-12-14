#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def once(x,old,new):
    if x.count(old)!=1:raise ValueError(old)
    return x.replace(old,new,1)
a=s.index("type rgEval struct {")
b=s.index("func newRGEval(",a)
shape=s[a:b]
shape=once(shape,"	layoutValid              bool\n","""	layoutValid              bool
	ma3159Bits               []uint64
	ma3159Dirty              int32
""")
s=s[:a]+shape+s[b:]
a=s.index("func (e *rgEval) addComps(")
b=s.index("// require changes",a)
f=s[a:b]
f=once(f,"	e.layoutValid = false\n","""	mode:=ma3159Mode.Load()
	if mode==0 {e.layoutValid=false}
""")
assert f.count("if e.ref[c] == 0 {")==2
f=f.replace("if e.ref[c] == 0 {","if e.ref[c] == 0 {\n e.ma3159Cross(c,mode)")
h="""
var ma3159Mode atomic.Uint32
var ma3159Scans,ma3159Hits,ma3159PeakWords atomic.Int64

func (e *rgEval) ma3159Cross(c int32,mode uint32) {
	if mode==1 {e.layoutValid=false; return}
	if mode!=2 || !e.layoutValid {return}
	word:=&e.ma3159Bits[uint(c)>>6]
	bit:=uint64(1)<<uint(c&63)
	if *word&bit==0 { e.ma3159Dirty++ } else { e.ma3159Dirty-- }
	*word ^= bit
}
"""
s=s[:a]+h+f+s[b:]
a=s.index("func (e *rgEval) updMeta(")
b=s.index("func (e *rgEval) setRaw(",a)
f=once(s[a:b],"if m != e.metaOf[v] {","if m != e.metaOf[v] && ma3159Mode.Load()==0 {")
s=s[:a]+f+s[b:]
a=s.index("func (e *rgEval) projectedPackBytes(")
b=s.index("func (e *rgEval) retainedBytes(",a)
f=once(s[a:b],'''	if e.layoutValid {
		return e.layoutBytes, e.layoutWrite
	}
	g := e.g''','''	mode:=ma3159Mode.Load()
	if e.layoutValid && (mode!=2 || e.ma3159Dirty==0) {
		ma3159Hits.Add(1)
		physical:=e.layoutBytes
		if mode!=0 {physical+=e.meta}
		return physical, e.layoutWrite
	}
	ma3159Scans.Add(1)
	g := e.g''')
f=once(f,'''	e.layoutValid, e.layoutBytes, e.layoutWrite = true, physical, rewrite
	return physical, rewrite''','''	cacheBytes:=physical
	if mode!=0 {cacheBytes-=e.meta}
	if mode==2 {
		if e.ma3159Bits==nil {
			e.ma3159Bits=make([]uint64,(len(e.ref)+63)/64)
			for old:=ma3159PeakWords.Load();int64(len(e.ma3159Bits))>old;old=ma3159PeakWords.Load(){
				if ma3159PeakWords.CompareAndSwap(old,int64(len(e.ma3159Bits))){break}
			}
		} else {
			clear(e.ma3159Bits)
		}
		e.ma3159Dirty=0
	}
	e.layoutValid, e.layoutBytes, e.layoutWrite = true, cacheBytes, rewrite
	return physical, rewrite''')
Path(sys.argv[2]).write_text(s[:a]+f+s[b:])
