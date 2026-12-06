from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func (k *repDXwalker) debugInfo(');z=s.index('\n// Port source',a)
f=s[a:z]
n='\n\t\tswitch op := c.u8(); {'
assert f.count(n)==1
f=f.replace(n,'''
		if ma109Run {
			if n:=c.repDXcachedDebugRun(k.f.Lim.MaxDebugOps-ops,ma109Word);n>0 {
				c.p+=int64(n)
				ops+=n-1
				continue
			}
		}'''+n,1)
extra='''// Research matrix switches. Deployable patches keep only measured paths.
var ma109Run bool
var ma109Word bool
var ma109ValueRead bool

// Only skip no-operand opcodes already resident within the checked source.
// The caller charges the exact number against the existing inclusive budget.
func (c *repDXcur) repDXcachedDebugRun(room int, wide bool) int {
	if c.err!=nil||c.b.err!=nil||room<0{return 0}
	s:=c.b
	p:=c.p
	j:=p-s.lo
	if p<0 || p>=c.end || p>=s.size || j<0 || j>=int64(len(s.buf)) || s.buf[j]<10{return 0}
	n:=min(c.end-p,s.size-p,int64(len(s.buf))-j)
	if int64(room)<n-1 {n=int64(room)+1}
	return repDXdebugPrefix(s.buf[j:j+n],wide)
}

func repDXdebugPrefix(b []byte, wide bool) int {
	i:=0
	if wide {
		const hi=uint64(0x8080808080808080)
		const ten=uint64(0x0a0a0a0a0a0a0a0a)
		for len(b)-i>=8 {
			x:=binary.LittleEndian.Uint64(b[i:])
			// Each byte already has its high bit set before subtracting 10,
			// so no borrow travels between byte lanes.
			if bad:= ^((((x|hi)-ten)|x))&hi;bad!=0 {
				return i+bits.TrailingZeros64(bad)/8
			}
			i+=8
		}
	}
	for i<len(b)&&b[i]>=10{i++}
	return i
}
'''
s=s[:a]+extra+f+s[z:]
a=s.index('func (k *repDXwalker) encValue(');z=s.index('\n// Port source',a)
f=s[a:z]
old='''		if !k.o.Masked {
			for i := int64(0); i < size; i++ {
				v |= uint32(c.b.span(c.p+i, 1)[0]) << (8 * uint(i))
			}
		}'''
assert f.count(old)==1
f=f.replace(old,'''		if !k.o.Masked {
			ok := false
			if ma109ValueRead {
				v,ok=repDXcachedAnnotationValue(c.b,c.p,size)
			}
			if !ok {'''+old.split('\n',1)[1].rsplit('\n',1)[0]+'''
			}
		}''')
extra='''// Existing extent/type checks still precede this bounded resident view.
func repDXcachedAnnotationValue(s *repDXwalkSource,p,n int64)(uint32,bool) {
	i:=p-s.lo
	if p<0 || p>s.size-n || i<0 || i>int64(len(s.buf))-n{return 0,false}
	b:=s.buf[i:i+n]
	switch n {
	case 1:return uint32(b[0]),true
	case 2:return uint32(binary.LittleEndian.Uint16(b)),true
	case 3:return uint32(b[0])|uint32(b[1])<<8|uint32(b[2])<<16,true
	case 4:return binary.LittleEndian.Uint32(b),true
	}
	return 0,false
}
'''
Path(dst).write_text(s[:a]+extra+f+s[z:])
