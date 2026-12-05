#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
dest=Path(sys.argv[2]);modes=set(sys.argv[3:])
assert modes <= {"skip","unroll","fast","b16","b128"}
assert len(modes & {"b16","b128"})<2
def scoped(begin,end,fn):
 global s
 a=s.index(begin);b=s.index(end,a+1)
 s=s[:a]+fn(s[a:b])+s[b:]
if modes & {"b16","b128"}:
 size=16 if "b16" in modes else 128
 scoped("func (x *dwDcoreIndex) indexBase(","\n// insertMixed",lambda z:z.replace("const batch = 64",f"const batch = {size}"))
def mixed(z):
 a=z.index("\tvar touch")
 b=z.index("\n\tfor j, m := range ms",a)
 pre=z[a:b]
 if "unroll" in modes:
    pre="""	var t0,t1,t2,t3 uint64
	i:=0
	for ;i+3<len(ms);i+=4{
		t0+=x.table[ms[i+0]>>x.tshift]
		t1+=x.table[ms[i+1]>>x.tshift]
		t2+=x.table[ms[i+2]>>x.tshift]
		t3+=x.table[ms[i+3]>>x.tshift]
	}
	for _, m := range ms[i:] {
		t0+=x.table[m>>x.tshift]
	}
	x.touch += t0+t1+t2+t3"""
 if "skip" in modes:
    pre="""	// For a small table the extra warm-up loads can cost more than they hide.
	if len(x.table)>4096 {
"""+ "\n".join("\t"+v for v in pre.splitlines())+"\n\t}"
 z=z[:a]+pre+z[b:]
 if "fast" in modes:
    old="\tfor j, m := range ms {\n\t\tx.insertM(m, offs[j])\n\t}"
    assert z.count(old)==1
    z=z.replace(old,'''	emptyFast := x.p.MaxProbe > 0 && x.p.Slots > 0
	for j, m := range ms {
		slot:=m>>x.tshift
		if emptyFast && x.table[slot] == 0 {
			tag := (m >> 8) & 0xffffff
			x.table[slot] = tag<<dwDcore_posBits | uint64(offs[j]+1)
			x.Anchors++
			continue
		}
		x.insertM(m, offs[j])
	}''')
 return z
scoped("func (x *dwDcoreIndex) insertMixed(","\nfunc (x *dwDcoreIndex) insert(",mixed)
dest.write_text(s)
