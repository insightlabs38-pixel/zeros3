from pathlib import Path
import sys
src,dst,mode=sys.argv[1:]
s=Path(src).read_text()
if mode not in ('one','word','loop','base'): raise ValueError(mode)
u="func (c *repDXcur) leb() (v uint32, n int) {"
v="func (c *repDXcur) sleb() int32 {"
assert s.count(u)==s.count(v)==1
helper='''// Only borrow bytes already resident in the valid checked source window.
func (c *repDXcur) repDXcachedLEB() []byte {
	if c.err!=nil || c.b.err!=nil {return nil}
	p:=c.p
	if p<0 || p<c.b.lo || p>=c.end || p>=c.b.size{return nil}
	at:=p-c.b.lo
	if at>=int64(len(c.b.buf)){return nil}
	n:=min(5,c.end-p,c.b.size-p,int64(len(c.b.buf))-at)
	return c.b.buf[at:at+n:at+n]
}
'''
one='''		if b:=c.repDXcachedLEB();len(b)!=0 && b[0]&0x80==0 {
			c.p++
			return uint32(b[0]),1
		}'''
son='''		if b:=c.repDXcachedLEB();len(b)!=0 && b[0]&0x80==0 {
			c.p++
			return int32(int8(b[0]<<1))>>1
		}'''
word='''		if b:=c.repDXcachedLEB();len(b)!=0 {
			if b[0]&0x80==0 {c.p++;return uint32(b[0]),1}
			if len(b)>=4 {
				t:=binary.LittleEndian.Uint32(b)
				if m:=(^t)&0x80808080;m!=0 {
					n:=1+bits.TrailingZeros32(m)/8
					x:=(t&0x7f)|((t>>1)&0x3f80)|((t>>2)&0x1fc000)|((t>>3)&0xfe00000)
					c.p+=int64(n)
					return x&((uint32(1)<<(7*n))-1),n
				}
			}
		}'''
sword='''		if b:=c.repDXcachedLEB();len(b)!=0 {
			if b[0]&0x80==0 {c.p++;return int32(int8(b[0]<<1))>>1}
			if len(b)>=4 {
				t:=binary.LittleEndian.Uint32(b)
				if m:=(^t)&0x80808080;m!=0 {
					n:=1+bits.TrailingZeros32(m)/8
					x:=(t&0x7f)|((t>>1)&0x3f80)|((t>>2)&0x1fc000)|((t>>3)&0xfe00000)
					shift:=uint(32-7*n)
					c.p+=int64(n)
					return int32(x<<shift)>>shift
				}
			}
		}'''
loop='''		var x uint32
		for i,b:=range c.repDXcachedLEB(){
			if i==4 && b&0xf0!=0{break}
			x|=uint32(b&0x7f)<<(7*i)
			if b&0x80==0 {c.p+=int64(i+1);return x,i+1}
		}'''
sloop='''		var x uint32
		for i,b:=range c.repDXcachedLEB(){
			x|=uint32(b&0x7f)<<(7*i)
			if b&0x80==0 {
				shift:=7*(i+1)
				if shift<32&&b&0x40!=0{x|= ^uint32(0)<<shift}
				c.p+=int64(i+1)
				return int32(x)
			}
		}'''
if mode == 'one':
 helper='''// This path only inspects the single checked already-resident byte.
func (c *repDXcur) repDXcachedByte() (byte,bool) {
	v:=c.b
	p:=c.p
	j:=p-v.lo
	if c.err==nil && v.err==nil && p>=0 && p<c.end && p<v.size && uint64(j)<uint64(len(v.buf)){
		return v.buf[j],true
	}
	return 0,false
}
'''
 one=one.replace('b:=c.repDXcachedLEB();len(b)!=0 && b[0]&0x80==0','b,ok:=c.repDXcachedByte();ok && b&0x80==0').replace('b[0]','b')
 son=son.replace('b:=c.repDXcachedLEB();len(b)!=0 && b[0]&0x80==0','b,ok:=c.repDXcachedByte();ok && b&0x80==0').replace('b[0]','b')
if mode != 'base':
 fast={
 'one':(one,son),
 'word':(word,sword),
 'loop':(loop,sloop),
 }[mode]
 s=s.replace(u,helper+'\n'+u+'\n\tif c.lim.MaxLEB==5 {\n'+fast[0]+'\n\t}',1)
 s=s.replace(v,v+'\n\tif c.lim.MaxLEB==5 {\n'+fast[1]+'\n\t}',1)
Path(dst).write_text(s)
