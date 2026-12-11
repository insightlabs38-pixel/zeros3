from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(q/'ma1365/src/zeros3.go').read_text()
s=s.replace('if ma1365Enabled.Load() && srv.store.ma1365ScratchUseful(page)','if srv.store.listManifestScratchUseful(page)')
a=s.index('// Test-only mode and accounting')
b=s.index('// Probe page geometry',a)
s=s[:a]+s[b:]
s=s.replace('ma1365ScratchUseful','listManifestScratchUseful').replace('ma1365ScratchManifestTime','manifestCreatedAtScratch').replace('ma1365RawHit.Add(1);','').replace('\n ma1365Fallback.Add(1)','')
assert 'ma1365' not in s
(p/'src/zeros3.go').write_text(s)
t=(q/'ma1359/src/ma1359_signed_list_linux_test.go').read_text().replace('MA1359','MA1366')
t=t.replace('for _, mode := range []bool{false, true}', 'for _, mode := range []bool{true}')
t=t.replace('\n\t\t\tma1359Enabled.Store(mode)\n\t\t\tdefer ma1359Enabled.Store(false)','')
a='want := read()'
t=t.replace(a,'''want := read()
   page,pe:=s.ListObjectsV2("b","","","",1000);mustOK(t,pe)
   if !s.listManifestScratchUseful(page){t.Fatal("maintenance fixture did not enter scratch path")}''')
(p/'src/ma1366_test.go').write_text(t)
