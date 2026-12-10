from pathlib import Path
p=Path(__file__).resolve().parent
parent=p.parent
orig=(parent/'df6566/pristine/zeros3.go').read_text()
replacement=(parent/'ma1038/replacement.txt').read_text()
a=orig.index('// BuildWIndex indexes base with')
b=orig.index('func dwDcore_readFull',a)
(p/'src'/'zeros3.go').write_text(orig[:a]+replacement+'\n'+orig[b:])
a=replacement.index('func dwDcoreBuildWIndex(')
r=replacement[a:].replace('dwDcoreBuildWIndex(', 'ma1042Build(',1).replace('known *[32]byte)', 'known *[32]byte,mode int)',1)
old='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  for i:=int64(0);i<owned;i++ {
   if x.sampled(h) {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}'''
new='''  h:=dwDcore_rollInit(b[:w])
  owned:=min(int64(chunk),size-w+1-start)
  var last uint64
  var consecutive uint8
  var recent [16]struct{h uint64; n uint8}
  for i:=int64(0);i<owned;i++ {
   if x.sampled(h) {
    keep:=true
    if mode==1 {
     if h!=last {last=h;consecutive=0}
     if consecutive>=uint8(p.Slots) {keep=false} else {consecutive++}
    } else if mode==2 {
     v:=&recent[(h^(h>>17))&15]
     if h!=v.h {v.h=h;v.n=0}
     if v.n>=uint8(p.Slots) {keep=false} else {v.n++}
    }
    if keep {a.h=append(a.h,h);a.pos=append(a.pos,uint32(i))}
   }'''
assert r.count(old)==1
r=r.replace(old,new,1)
(p/'src'/'ma1042_variants_test.go').write_text('package main\nimport ("io";"sync";"sync/atomic";"crypto/sha256";"math/bits")\n'+r)
