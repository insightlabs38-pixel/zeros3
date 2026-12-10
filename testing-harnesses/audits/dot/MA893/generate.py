from pathlib import Path
import re
s=Path("ma879/pristine/zeros3.go").read_text()
i=s.index("func repSNencodeBlock(");j=s.index("// Port source:",i);a=s[i:j]
a="""type ma893Probe struct {want []byte; checked int}
var ma893Mode atomic.Int32
var ma893GoEarly atomic.Int64
var ma893CPPEarly atomic.Int64
func (p *ma893Probe) check(b []byte,n int) bool {
 if n>len(p.want){return false}
 if n-p.checked<512{return true}
 if !bytes.Equal(b[p.checked:n],p.want[p.checked:n]){return false}
 p.checked=n
 return true
}

"""+a
sig="func repSNencodeBlock(dst, src []byte) (d int) {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma893GoBlock(dst,src,nil)
}
func ma893GoBlock(dst,src []byte,p *ma893Probe)(d int) {
""",1)
a,n=re.subn(r"(?m)^(\s*d \+= repSNemit(?:Literal|Copy).*?)$",r"\1"+"""
 if p!=nil && !p.check(dst,d) {ma893GoEarly.Add(1);return -1}""",a)
assert n>=3
a+="""
func ma893EncodeGo(src,want []byte)[]byte {
 if len(src)==0{return []byte{0}}
 dst:=make([]byte,binary.MaxVarintLen32+len(src)+len(src)/6+32)
 k:=binary.PutUvarint(dst,uint64(len(src)))
 if len(want)<k || !bytes.Equal(dst[:k],want[:k]) {ma893GoEarly.Add(1);return nil}
 p:=ma893Probe{want:want[k:]}
 n:=ma893GoBlock(dst[k:],src,&p)
 if n<0{return nil}
 return dst[:k+n]
}

"""
s=s[:i]+a+s[j:]
i=s.index("func repSNencodeCPPHash(");j=s.index("// Port source:",i);a=s[i:j]
sig="func repSNencodeCPPHash(src []byte, top uint, hf func(u, mask uint32) uint32) []byte {"
assert a.count(sig)==1
a=a.replace(sig,sig+"""
 return ma893CPPHash(src,top,hf,nil)
}
func ma893CPP(src,want []byte,top uint)[]byte {
 p:=ma893Probe{want:want}
 return ma893CPPHash(src,top,func(u,mask uint32)uint32{return repSNhashMask(u,mask,top)},&p)
}
func ma893CPPHash(src []byte,top uint,hf func(u,mask uint32)uint32,p *ma893Probe)[]byte {
""",1)
a,n=re.subn(r"(?m)^(\s*d \+= repSNemit(?:Literal|Copy).*?)$",r"\1"+"""
 if p!=nil && !p.check(dst,d) {ma893CPPEarly.Add(1);return nil}""",a)
assert n>=5
s=s[:i]+a+s[j:]
i=s.index("func repSSEncode(");j=s.index("// Port source:",i);a=s[i:j]
old="if f != nil && bytes.Equal(f(dec), rb.Payload) {"
assert a.count(old)==1
a=a.replace(old,'''if f==nil{continue}
 mode:=ma893Mode.Load()
 var guess []byte
 switch {
 case p==repSSPredGo && mode&1!=0:
  guess=ma893EncodeGo(dec,rb.Payload)
 case (p==repSSPredCPP || p==repSSPredCPP15) && mode&2!=0:
  top:=uint(14);if p==repSSPredCPP15{top=15}
  guess=ma893CPP(dec,rb.Payload,top)
 default:
  guess=f(dec)
 }
 if guess!=nil && bytes.Equal(guess,rb.Payload) {''',1)
s=s[:i]+a+s[j:]
Path("ma893/src/zeros3.go").write_text(s)
