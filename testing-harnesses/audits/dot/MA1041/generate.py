from pathlib import Path
p=Path(__file__).resolve().parent
parent=p.parent
orig=(parent/'df6566/pristine/zeros3.go').read_text()
r=(parent/'ma1038/replacement.txt').read_text()
r=r[r.index('func dwDcoreBuildWIndex('):]
r=r.replace('func dwDcoreBuildWIndex(base io.ReaderAt, size int64, p dwDcoreParams, workers int, known *[32]byte)', 'func ma1041Build(base io.ReaderAt, size int64, p dwDcoreParams, workers int, known *[32]byte, chunk int64, prefetch int)')
assert 'const chunk=1<<20' in r
r=r.replace(' const chunk=1<<20','',1)
r=r.replace('chunk+p.Window-1','chunk+int64(p.Window)-1')
r=r.replace(' var first atomic.Pointer[dwDcore_wBuildError]',' var first atomic.Pointer[dwDcore_wBuildError]\n var touch uint64',1)
o='''  for i,h:=range a.h {if x.insertSeq(h,a.start+int64(a.pos[i])){x.Anchors++}}'''
n='''  if prefetch<=0 {
   for i,h:=range a.h {if x.insertSeq(h,a.start+int64(a.pos[i])){x.Anchors++}}
   return
  }
  var batch [128]uint64
  for i:=0;i<len(a.h);i+=prefetch{
   end:=min(len(a.h),i+prefetch)
   for j,h:=range a.h[i:end] {
    m:=dwDcore_mix64(h);batch[j]=m
    touch+=x.table[m>>x.tshift]
   }
   for j,m:=range batch[:end-i] {
    if x.ma1041Mixed(m,a.start+int64(a.pos[i+j])){x.Anchors++}
   }
  }'''
assert r.count(o)==1
r=r.replace(o,n,1)
r=r.replace(' return x,nil\n}', ' if prefetch>0 {ma1041Keep.Store(touch)}\n return x,nil\n}',1)
a=orig.index('func (x *dwDcoreWIndex) insertSeq(');b=orig.index('\n}\n',a)+3
m=orig[a:b].replace('insertSeq(h uint64','ma1041Mixed(m uint64',1).replace('\n\tm := dwDcore_mix64(h)','',1)
(p/'src'/'ma1041_variants_test.go').write_text('package main\nimport ("io";"sync";"sync/atomic";"crypto/sha256";"math/bits")\nvar ma1041Keep atomic.Uint64\n'+r+'\n'+m)
a=orig.index('// BuildWIndex indexes base with');b=orig.index('func dwDcore_readFull',a)
s=orig[:a]+(parent/'ma1038/replacement.txt').read_text()+'\n'+orig[b:]
(p/'src'/'zeros3.go').write_text(s)
