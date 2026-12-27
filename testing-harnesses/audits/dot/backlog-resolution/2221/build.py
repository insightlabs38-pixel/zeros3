from pathlib import Path
d=Path(__file__).parent
p=Path('/tmp/zs-base223/zeros3.go')
s=p.read_text()
at=s.index('func repIRMaterializeRange(')
end=s.index('\n\tnu := len(sk.Units)',at)
helper='''// repIRStoredOnlyRange reconstructs stored-only streams directly. There are
// no preceding coded bits, so every five-byte stored header is byte aligned.
func repIRStoredOnlyRange(sk *repIRSkeleton, ix *repIRRangeIndex, plainAt func(int64,int64)([]byte,error), a,b int64, need *repIRRangeNeeds) ([]byte,bool,error) {
 if len(sk.Units)!=0 || len(ix.UnitBits)!=0 || sk.TailPadLen!=0 { return nil,false,nil }
 var end int64
 for _,m:=range sk.Blocks {
  if m.Kind!=repDFStored || m.StoredLen<0 || m.StoredLen>65535 || !m.AutoPad && m.PadLen!=5 { return nil,false,nil }
  end+=5+int64(m.StoredLen)
 }
 if len(sk.Blocks)==0 || end!=int64(sk.StreamLen) {return nil,false,nil}
 out:=make([]byte,0,b-a)
 var wire,plain int64
 appendSpan:=func(from int64,data []byte){lo,hi:=max(a,from),min(b,from+int64(len(data)));if lo<hi{out=append(out,data[lo-from:hi-from]...)}}
 for _,m:=range sk.Blocks{
  var h [5]byte
  if m.Final { h[0]=1 }
  if !m.AutoPad {h[0]|=m.PadBits<<3}
  n:=uint16(m.StoredLen)
  binary.LittleEndian.PutUint16(h[1:3],n);binary.LittleEndian.PutUint16(h[3:5],^n)
  appendSpan(wire,h[:])
  wire+=5
  lo,hi:=max(a,wire),min(b,wire+int64(n))
  if lo<hi {
   data,err:=plainAt(plain+lo-wire,plain+hi-wire)
   if err!=nil{return nil,true,err}
   if int64(len(data))!=hi-lo{return nil,true,repIRcorrupt("stored range plaintext fetch returned %d bytes",len(data))}
   out=append(out,data...);need.PlainBytes+=hi-lo
  }
  wire+=int64(n);plain+=int64(n)
  if wire>=b {break}
 }
 if int64(len(out))!=b-a{return nil,true,repIRcorrupt("stored range coverage")}
 need.OutBytes=len(out)
 return out,true,nil
}

'''
# Insert helper ahead of comment for original materializer; use exact function source as stock oracle.
comment=s.rfind('// Port source:',0,at)
a=s.index('func repIRMaterializeRange(')
# next function marker located reliably via original source
start_next=s.index('\n// Port source: zeros3-z3/ir/rc.go',a+1)
old=s[a:start_next]
# omit trailing source comment from stock if present; harmless
(d/'stock_oracle_test.go').write_text('package main\nimport("bytes";"fmt";"sort")\n'+old.replace('func repIRMaterializeRange(', 'func stockStoredRange2221('))
s=s[:end]+'''
 if out,ok,err:=repIRStoredOnlyRange(sk,ix,plainAt,a,b,&need);ok{return out,need,err}
'''+s[end:]
s=s[:comment]+helper+s[comment:]
(d/'modified.go').write_text(s)
