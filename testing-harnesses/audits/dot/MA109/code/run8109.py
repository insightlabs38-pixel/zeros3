from pathlib import Path
import sys
src,dst=sys.argv[1:];s=Path(src).read_text()
a=s.index('func (k *repDXwalker) debugInfo(');z=s.index('\n// Port source',a)
body=s[a:z]
old='''		case op == 9:
			k.leb1(c, repDXSpString, repDXClDebug, slots)
		}'''
assert body.count(old)==1
body=body.replace(old,'''		case op == 9:
			k.leb1(c, repDXSpString, repDXClDebug, slots)
		case op >= 10:
			n := c.repDXskipDebugSpecial(k.f.Lim.MaxDebugOps-ops)
			ops += n
		}''')
extra='''// The current debug walker has no operands or callbacks for special opcodes.
// Only bulk-skip a full eight-byte run already inside the checked window,
// and charge every skipped byte to the existing opcode work limit.
func (c *repDXcur) repDXskipDebugSpecial(room int) int {
	s:=c.b; p:=c.p; at:=p-s.lo
	if room<8 || s.err!=nil || p<0 || p>c.end || p>s.size || at<0 {return 0}
	n:=min(int64(room),c.end-p,s.size-p,int64(len(s.buf))-at)
	if n<8{return 0}
	b:=s.buf[at:at+n]
	const high=uint64(0x8080808080808080)
	const ten=uint64(0x0a0a0a0a0a0a0a0a)
	i:=0
	for len(b)-i>=8 {
		w:=binary.LittleEndian.Uint64(b[i:])
		if bad:= ^(((w|high)-ten)|w)&high;bad!=0 {
			if i==0{return 0}
			i+=bits.TrailingZeros64(bad)/8
			c.p+=int64(i)
			return i
		}
		i+=8
	}
	for i<len(b) && b[i]>=10{i++}
	c.p+=int64(i)
	return i
}
'''
Path(dst).write_text(s[:a]+extra+body+s[z:])
