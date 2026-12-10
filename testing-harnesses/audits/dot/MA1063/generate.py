from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'df6566/pristine/zeros3.go').read_text()
o='''	out := make([]byte, n*w)
	if p == nil {
		if b.DT == cd {
			copy(out, b.Data)
			return out, nil
		}'''
n='''    if ma1063Mode.Load()&1!=0 && p==nil && b.DT==cd {
      return b.Data[:n*w],nil
    }
	out := make([]byte, n*w)
	if p == nil {
		if b.DT == cd {
			copy(out, b.Data)
			return out, nil
		}'''
assert s.count(o)==1
s=s.replace(o,n,1)
a=s.index('func ncNumcoreApplyResidual(');b=s.index('\n}\n',a)+3
helper=s[a:b].replace('func ncNumcoreApplyResidual(res ncNumcoreResidual, w int, resid, pred []byte) []byte {\n\tout := make([]byte, len(resid))','func ma1063ApplyInto(out []byte,res ncNumcoreResidual, w int, resid, pred []byte) {',1)
helper=helper.replace('\n\treturn out\n','\n',1)
o='''				if err == nil {
					words = ncNumcoreApplyResidual(ncNumcoreRKey, w, resid, pred)
				}'''
n='''				if err == nil {
                    mode:=ma1063Mode.Load()
                    if mode&2!=0&&wd.Narrow==0&&len(resid)==len(dst)&&len(pred)==len(dst) {
                     ma1063ApplyInto(dst,ncNumcoreRKey,w,resid,pred)
                     ma1063Direct.Add(1)
                     return nil
                    }
                    if mode&4!=0&&wd.Narrow!=0&&w==2&&len(resid)==n*w&&len(pred)==n*w&&len(dst)==n*4 {
                     ma1063WidenInto(dst,cd,resid,pred)
                     ma1063Widen.Add(1)
                     return nil
                    }
					words = ncNumcoreApplyResidual(ncNumcoreRKey, w, resid, pred)
				}'''
assert s.count(o)==1
s=s.replace(o,n,1)
(p/'src'/'zeros3.go').write_text(s)
(p/'src'/'ma1063_helpers_test.go').write_text('package main\nimport ("encoding/binary";"math";"sync/atomic")\n'+helper+'''
var ma1063Mode,ma1063Direct,ma1063Widen atomic.Int64
func ma1063WidenInto(out []byte,cd ncNumcoreDType,r,p []byte) {
 for i:=0;i<len(r)/2;i++{
  y:=binary.LittleEndian.Uint16(p[2*i:])
  z:=binary.LittleEndian.Uint16(r[2*i:])
  h:=ncNumcore_unkey2(ncNumcore_key2(y)+ncNumcore_unzigzag2(z))
  var b uint32
  if cd==ncNumcoreDBF16 {b=uint32(h)<<16} else {
   e:=uint32(h>>10)&31
   if e>0&&e<31 {b=uint32(h&0x8000)<<16|(e+112)<<23|uint32(h&1023)<<13}
   else {b=math.Float32bits(float32(ncNumcoreF16ToF64(uint32(h))))}
  }
  binary.LittleEndian.PutUint32(out[4*i:],b)
 }
}
'''.replace('\n   else',' else').replace('\n  else',' else'))
r=(p.parent/'ma1059/receipt_test.go').read_text().replace('ma1059','ma1063').replace('MA1059','MA1063')
r=r.replace(';"sync/atomic"','').replace('var ma1063Mode atomic.Int64','')
r=r.replace('[][]int64{{0,1,0},{1,0,0},{0,0,1}}','[][]int64{{0,1,2,7,0},{7,0,2,0,1},{0,7,1,2,0}}')
r=r.replace('ma1063Mode.Store(mode)','ma1063Mode.Store(mode);ma1063Direct.Store(0);ma1063Widen.Store(0)')
r=r.replace('alloc=%d encode=%d decode=%d hash=%x','alloc=%d encode=%d decode=%d direct=%d widen=%d hash=%x')
r=r.replace('dec.Nanoseconds(),sha)','dec.Nanoseconds(),ma1063Direct.Load(),ma1063Widen.Load(),sha)')
(p/'src'/'ma1063_real_test.go').write_text(r)
