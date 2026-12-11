from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1376/src/zeros3.go').read_text()
a='var ma1376XMLMode atomic.Int32'
assert s.count(a)==1
s=s.replace(a,'var ma1388ReadScratch atomic.Bool\n'+a)
a='if groupedTimes == nil && srv.store.listManifestScratchUseful(page) {'
assert s.count(a)==1
s=s.replace(a,'if groupedTimes == nil && ma1388ReadScratch.Load() && srv.store.listManifestScratchUseful(page) {')
(p/'src/zeros3.go').write_text(s)
