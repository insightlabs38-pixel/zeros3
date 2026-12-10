from pathlib import Path
here=Path(__file__).resolve().parent
s=(here.parent/'ma879/pristine/zeros3.go').read_text()
p=s.index('type carRep struct {')
q=s.index('// carSniff is',p)
a=s[p:q]
def r(old,new):
 global a
 assert a.count(old)==1,(old,a.count(old))
 a=a.replace(old,new,1)
r('idxMemo []byte','idxMemo []byte\n sizeOnce sync.Once\n sizeMemo int64')
r('func (rep *carRep) payloadSize() int64 {','''func (rep *carRep) payloadSize() int64 {
 if ma905Mode.Load() & 2 == 0 {return rep.ma905ScanSize()}
 rep.sizeOnce.Do(func(){rep.sizeMemo=rep.ma905ScanSize()})
 return rep.sizeMemo
}
func (rep *carRep) ma905ScanSize() int64 {
 ma905Scans.Add(1)''')
r('func (rep *carRep) buildDerivedIndex() []byte {','func (rep *carRep) buildDerivedIndex() []byte {\n ma905Indexes.Add(1)')
r('if cache := c.env.Cache; cache != nil {','if cache := c.env.Cache; cache != nil && !ma905Cold.Load() {')
x=a.index('func carReadRange(')
a0,a=a[:x],a[x:]
r('idx = rep.indexBytesOrRebuilt()','if ma905Mode.Load() & 1 == 0 {idx = rep.indexBytesOrRebuilt()}')
r('if err := emit(idx); err != nil {','if pos < end && rep.v2 && ma905Mode.Load() & 1 != 0 {idx=rep.indexBytesOrRebuilt()}\n if err := emit(idx); err != nil {')
(here/'src/zeros3.go').write_text(s[:p]+a0+a+s[q:])
