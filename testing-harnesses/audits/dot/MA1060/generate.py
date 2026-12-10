from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1058/receipt_test.go').read_text()
a=r.index('func ma1058Proxy(');b=r.index('func ma1058NarrowWord',a)
f=r[a:b].replace('ma1058Proxy(', 'ncNumcore_nrcProxyKey(',1)
f=f.replace('w:=d.Width();n:=len(t)/w;sh,m:=ncNumcore_expShiftMask(d);emax:=0',
'''w:=d.Width();n:=len(t)/w
 if n>8192 {return ncNumcore_nrcProxy(d,ncNumcoreMakeResidual(ncNumcoreRKey,w,t,p),p)}
 sh,m:=ncNumcore_expShiftMask(d);emax:=0''')
a=s.index('func (e *ncNumcore_encoder) readTarget')
s=s[:a]+'''// nrcProxyKey computes the same small-sample score without materializing
// temporary residual/exponent arrays. Wide structured trials keep their path.
'''+f+'\n'+s[a:]
o='list[i].cost = ncNumcore_nrcProxy(t.DT, ncNumcoreMakeResidual(ncNumcoreRKey, int(w), tw, pred), pred)'
assert s.count(o)==1
s=s.replace(o,'list[i].cost = ncNumcore_nrcProxyKey(t.DT, tw, pred)',1)
a=s.index('func ncNumcoreNarrow(');b=s.index('\n}\n',a)+3
old=s[a:b]
new='''func ncNumcoreNarrow(src []byte, to ncNumcoreDType) (dst []byte, ok bool) {
 n:=len(src)/4
 if n==0 {return make([]byte,0),true}
 first:=binary.LittleEndian.Uint32(src)
 if to==ncNumcoreDBF16 {
  if first&0xffff!=0 {return nil,false}
  dst=make([]byte,2*n)
  for i:=range n {
   b:=binary.LittleEndian.Uint32(src[4*i:])
   if b&0xffff!=0{return nil,false}
   binary.LittleEndian.PutUint16(dst[2*i:],uint16(b>>16))
  }
  return dst,true
 }
 h,ok:=ncNumcore_narrowHalf(first)
 if !ok{return nil,false}
 dst=make([]byte,2*n)
 binary.LittleEndian.PutUint16(dst,h)
 for i:=1;i<n;i++{
  h,ok:=ncNumcore_narrowHalf(binary.LittleEndian.Uint32(src[4*i:]))
  if !ok{return nil,false}
  binary.LittleEndian.PutUint16(dst[2*i:],h)
 }
 return dst,true
}

func ncNumcore_narrowHalf(b uint32)(uint16,bool) {
 e:=(b>>23)&255
 if e>=113&&e<=142 {
  // A normal binary16 exponent is in range. Exactness is then exactly
  // the 13 dropped mantissa bits being zero.
  if b&8191!=0{return 0,false}
  return uint16((b>>16)&0x8000|((e-112)<<10)|(b>>13)&1023),true
 }
 // Unusual values, including subnormals and NaN payloads, retain the
 // same legacy roundtrip test rather than changing narrowing choices.
 h:=ncNumcoreF64ToF16(float64(math.Float32frombits(b)))
 return uint16(h),math.Float32bits(float32(ncNumcoreF16ToF64(h)))==b
}
'''
s=s[:a]+new+s[b:]
(p/'src'/'zeros3.go').write_text(s)
(p/'src'/'ma1060_ref_test.go').write_text('package main\nimport("encoding/binary";"math")\n'+old.replace('ncNumcoreNarrow(','ma1060OldNarrow(',1))
r=r[r.index('func ma1058Inputs'):r.index('var ma1058Float')]
r=r.replace('MA1058','MA1060').replace('ma1058Proxy','ncNumcore_nrcProxyKey')
r=r.replace('z,b0:=ncNumcoreNarrow','z,b0:=ma1060OldNarrow')
r=r.replace('for _,m:=range []int{1,2,3}', 'for _,m:=range []int{1}').replace('ma1058Narrow(x[:],fmt,m)','ncNumcoreNarrow(x[:],fmt)').replace('mode%d",b,fmt,m','mode%d",b,fmt,m')
r=r.replace('range 2<<20','range 250000')
(p/'src'/'ma1060_test.go').write_text('package main\nimport("testing";"math";"math/rand";"encoding/binary";"bytes")\n'+r)
