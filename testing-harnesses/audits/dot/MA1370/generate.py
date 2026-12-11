from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1368/src/zeros3.go').read_text()
s=s.replace('var ma1368ListMode atomic.Uint32\n\n','')
a='mode:=ma1368ListMode.Load()\n if mode&1!=0{groupedTimes,groupedErrors=srv.store.listBatchManifestTimes(page,h)}'
assert s.count(a)==1
s=s.replace(a,'groupedTimes,groupedErrors=srv.store.listBatchManifestTimes(page,h)')
a='if groupedTimes==nil&&mode&2!=0&&srv.store.listManifestScratchUseful(page)'
assert s.count(a)==1
s=s.replace(a,'if groupedTimes==nil&&srv.store.listManifestScratchUseful(page)')
assert 'ma1368' not in s
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1360/src/ma1360_test.go').read_text().replace('MA1360','MA1370')
a='if (times != nil) != mode {'
assert a in t
t=t.replace(a,'if !mode&&!s.listManifestScratchUseful(page){t.Fatal("default-cache raw page should use scratch")}\n'+a)
(p/'src/ma1370_test.go').write_text(t)
t=(q/'ma1366/src/ma1366_fallback_test.go').read_text().replace('MA1366','MA1370')
(p/'src/ma1370_fallback_test.go').write_text(t)
