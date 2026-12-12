from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new)
# Use the otherwise identical synchronous pack writer only for promoted unknown
# writes, to measure startup overhead. This does not skip sync or validation.
rep('if ma1786Arm==2 && opt.ma1785UnknownPack','if ma1786Arm>=2 && opt.ma1785UnknownPack')
rep('opt.ma1785UnknownPack&&ma1786Arm==2','opt.ma1785UnknownPack&&ma1786Arm>=2')
rep('if ma1786Arm==2{','if ma1786Arm>=2{')
rep('func newPackWriter(f *os.File) *packWriter {','func newPackWriter(f *os.File, forceInline ...bool) *packWriter {')
rep('w.cur = packWBufPool.Get().(*packWBuf)\n\tif !w.async','if len(forceInline)!=0&&forceInline[0]{w.async=false}\n w.cur = packWBufPool.Get().(*packWBuf)\n\tif !w.async')
rep('capacity int) (*packBuilder, error) {','capacity int, forceInline ...bool) (*packBuilder, error) {')
rep('w: newPackWriter(f), comp: comp, entries: make([]packEntry, 0, capacity)','w: newPackWriter(f, forceInline...), comp: comp, entries: make([]packEntry, 0, capacity)')
rep('b, err := p.s.newPackBuilder(tierHot, p.comp, records)','b, err := p.s.newPackBuilder(tierHot, p.comp, records, ma1786Arm==3&&p.ma1786RecordsHint>0)')
p.write_text(s)
