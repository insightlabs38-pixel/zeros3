from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
old='func agSealPayload(ents []agEnt) []byte {\n\tb := binary.AppendUvarint(nil, uint64(len(ents)))'
assert s.count(old)==1
s=s.replace(old,'''var ma2885Arm atomic.Uint32

func ma2885VarLen(x uint64)int{return max(1,(bits.Len64(x)+6)/7)}

func agSealPayload(ents []agEnt) []byte {
	var b []byte
	if ma2885Arm.Load()&2!=0&&len(ents)>=64{
		size:=ma2885VarLen(uint64(len(ents)))
		for _,e:=range ents{size+=33+ma2885VarLen(uint64(e.loc.off))+ma2885VarLen(uint64(e.loc.n))}
		b=make([]byte,0,size)
	}
	b=binary.AppendUvarint(b,uint64(len(ents)))''',1)
a=s.index('func agReadSeal(')
b=s.index('// agScan lists',a)
x=s[a:b]
old='\tp = p[k:]\n\tprev := int64(agHeaderLen)'
assert x.count(old)==1
x=x.replace(old,'''	p = p[k:]
	if ma2885Arm.Load()&1!=0&&cnt>=64{ents=make([]agEnt,0,int(cnt))}
	prev := int64(agHeaderLen)''',1)
Path(sys.argv[2]).write_text(s[:a]+x+s[b:])
