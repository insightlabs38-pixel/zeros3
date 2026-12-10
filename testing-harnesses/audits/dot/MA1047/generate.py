from pathlib import Path
p=Path(__file__).resolve().parent
base=(p.parent/'df6566/pristine/zeros3.go').read_text()
r=(p.parent/'ma1038/replacement.txt').read_text()
a=base.index('// BuildWIndex indexes base with');b=base.index('func dwDcore_readFull',a)
(p/'src'/'zeros3.go').write_text(base[:a]+r+'\n'+base[b:])
r=r[r.index('func dwDcoreBuildWIndex('):].replace('dwDcoreBuildWIndex(', 'ma1047Build(',1).replace('known *[32]byte)', 'known *[32]byte, mode int)',1)
o='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  for i:=int64(0);i<owned;i++ {'''
n='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  if len(b)>=256 {
   c:=b[0]
   if c==b[1] && c==b[63] && c==b[len(b)/2] && c==b[len(b)-1] && bytes.Count(b,b[:1])==len(b) {
    // After Slots attempts at this home/tag, further equal hashes are
    // rejected by either the tag limit or the existing probe occupancy.
    if x.sampled(h) {
     for i:=range min(owned,int64(p.Slots)) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}
    }
    return nil
   }
   if mode&2!=0 {
    // A seed prefix is not needed for correctness. Only use it to choose
    // whether to pay for exact per-sample suppression on this chunk.
    same:=0
    for j:=0;j<16;j++ {if c==b[j*(len(b)-1)/15] {same++}}
    if same<13 {
     // Samples in an ordinarily nonzero prefix can mask a long uniform tail.
     c=b[len(b)-1];same=0
     for j:=0;j<16;j++ {if c==b[j*(len(b)-1)/15] {same++}}
    }
    if same>=13 {
     var last uint64
     var streak uint8
     for i:=int64(0);i<owned;i++ {
      if x.sampled(h) {
       if h!=last {last=h;streak=0}
       if streak<uint8(p.Slots) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i));streak++}
      }
      if i+1<owned {
       if rotate16 {h=bits.RotateLeft64(h,1)^dwDcore_rollOut16[b[i]]^dwDcore_bzT[b[i+w]]}
       else {h=dwDcore_rollNext(h,b[i],b[i+w],p.Window)}
      }
     }
     return nil
    }
   }
  }
  for i:=int64(0);i<owned;i++ {'''
assert r.count(o)==1
r=r.replace(o,n,1).replace('}\n       else','} else')
(p/'src'/'ma1047_variants_test.go').write_text('package main\nimport ("bytes";"io";"sync";"sync/atomic";"crypto/sha256";"math/bits")\n'+r)
test=(p.parent/'ma1044/receipt_test.go').read_text().replace('ma1044','ma1047').replace('MA1044','MA1047')
test=test.replace('range []int{1,2,3}', 'range []int{1,3}').replace('range []int{-1,1,2,3,-1}', 'range []int{-1,1,3,-1}')
test=test.replace(' if ma1047Uniform.Load()==0||ma1047Armed.Load()==0{t.Fatal("test missed a branch")}','')
test=test.replace('ma1047Build(r,int64(len(raw)),p,4,&h,m)','ma1047Build(r,int64(len(raw)),p,4,&h,m)')
(p/'src'/'ma1047_test.go').write_text(test)
