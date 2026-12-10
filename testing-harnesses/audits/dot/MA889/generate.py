from pathlib import Path
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func repSNencodeCPPHash(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSNencodeCPPHash(src []byte, top uint, hf func(u, mask uint32) uint32) []byte {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma889CPPHash(src,top,hf,nil)
}
type ma889Scratch struct {table []uint16; output []byte}
var ma889Mode atomic.Int32
var ma889NoCopyCalls atomic.Int64
var ma889ScratchCalls atomic.Int64

func ma889CPPReuse(src []byte,top uint,s *ma889Scratch)[]byte {
 return ma889CPPHash(src,top,func(u,mask uint32)uint32{return repSNhashMask(u,mask,top)},s)
}

func ma889CPPHash(src []byte,top uint,hf func(u,mask uint32)uint32,scratch *ma889Scratch)[]byte {
""",1)
old="dst := make([]byte, binary.MaxVarintLen32+n+n/6+64)"
assert a.count(old)==1
a=a.replace(old,"""dmax:=binary.MaxVarintLen32+n+n/6+64
 var dst []byte
 if scratch==nil {
  dst=make([]byte,dmax)
 }else{
  if cap(scratch.output)<dmax {scratch.output=make([]byte,dmax)}
  dst=scratch.output[:dmax]
  ma889ScratchCalls.Add(1)
 }""",1)
old='''	table := make([]uint16, tableSize)
	buf := append(append(make([]byte, 0, n+16), src...), make([]byte, 16)...) // loads may run 15 bytes past ip_limit'''
assert a.count(old)==1
a=a.replace(old,'''var table []uint16
 if scratch==nil {table=make([]uint16,tableSize)}else{
  if cap(scratch.table)<tableSize {scratch.table=make([]uint16,tableSize)}
  table=scratch.table[:tableSize]
  clear(table)
 }
 buf:=src
 if ma889Mode.Load()&1==0 {
  buf=append(append(make([]byte,0,n+16),src...),make([]byte,16)...)
 }else{
  ma889NoCopyCalls.Add(1)
 }''',1)
s=s[:i]+a+s[j:]
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
old="lz4an := &hcLz4z3Analyzer"
assert a.count(old)==1
a=a.replace(old,"var fastCPP ma889Scratch\n "+old,1)
old="if f != nil && bytes.Equal(f(dec), rb.Payload) {"
assert a.count(old)==1
a=a.replace(old,'''if f == nil {continue}
 var guess []byte
 if ma889Mode.Load()&2!=0 && (p==repSSPredCPP || p==repSSPredCPP15) {
  top:=uint(14);if p==repSSPredCPP15 {top=15}
  guess=ma889CPPReuse(dec,top,&fastCPP)
 }else{
  guess=f(dec)
 }
 if bytes.Equal(guess,rb.Payload) {''',1)
s=s[:i]+a+s[j:]
Path("ma889/src/zeros3.go").write_text(s)
