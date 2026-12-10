from pathlib import Path
p=Path(__file__).resolve().parent
parent=p.parent
orig=(parent/'df6566/pristine/zeros3.go').read_text()
replacement=(parent/'ma1038/replacement.txt').read_text()
a=orig.index('// BuildWIndex indexes base with')
b=orig.index('func dwDcore_readFull',a)
(p/'src'/'zeros3.go').write_text(orig[:a]+replacement+'\n'+orig[b:])
a=replacement.index('func dwDcoreBuildWIndex(')
r=replacement[a:].replace('dwDcoreBuildWIndex(', 'ma1044Build(',1).replace('known *[32]byte)', 'known *[32]byte,mode int)',1)
old='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  for i:=int64(0);i<owned;i++ {
   if x.sampled(h) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}'''
new='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  c0:=b[0]
  if mode&1!=0 && len(b)>=256 && c0==b[1] && c0==b[63] && c0==b[len(b)/2] && c0==b[len(b)-1] && bytes.Count(b,b[:1])==len(b) {
   // The same full hash has one home and tag; later attempts cannot add
   // entries after the slot limit or once the probe window is full.
   ma1044Uniform.Add(1)
   if x.sampled(h) {
    for i:=range min(owned,int64(p.Slots)) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}
   }
   return nil
  }
  cut:=int(owned)+1
  if mode&2!=0&&x.nbits>0 {cut=min(cut,max(256,2*int(owned>>x.nbits)+64))}
  var last uint64
  var streak uint8
  armed:=false
  for i:=int64(0);i<owned;i++ {
   if x.sampled(h) {
    keep:=true
    if len(a.h)>=cut {
     if !armed {ma1044Armed.Add(1);armed=true}
     if h!=last {last=h;streak=0}
     if streak>=uint8(p.Slots) {keep=false} else {streak++}
    }
    if keep {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}
   }'''
assert r.count(old)==1
r=r.replace(old,new,1)
(p/'src'/'ma1044_variants_test.go').write_text('package main\nimport ("bytes";"io";"sync";"sync/atomic";"crypto/sha256";"math/bits")\nvar ma1044Uniform,ma1044Armed atomic.Int64\n'+r)
