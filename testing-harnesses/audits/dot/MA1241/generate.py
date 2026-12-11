from pathlib import Path
p=Path(__file__).resolve().parent
engine=p/'src/zeros3.go'
s=engine.read_text()
def one(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
one('func clipScanBuffer(size, win int64) (int64, *sync.Pool) {','''func clipScanBuffer(size, win int64) (int64, *sync.Pool) {
 if ma1241Mode.Load()!=1{return win,nil}
''')
one('w := &scanWindow{charge: win,', '''ma1241Peak(&ma1241ActualPeak,ma1241Actual.Add(capBytes))
 w := &scanWindow{charge: win,''')
one('w.buf, w.data = nil, nil\n\tremoteScanHeld.Add(-w.charge)', '''ma1241Actual.Add(-int64(cap(*w.buf)))
 w.buf, w.data = nil, nil
 remoteScanHeld.Add(-w.charge)''')
engine.write_text(s)
src=(p.parent/'ma1238/receipt_test.go').read_text().replace('MA1238MixedScanPeer','MA1241MixedScanStockAA').replace('ma1238','ma1241').replace('ma1231','ma1241')
src=src.replace('TestMA1241MixedScanStockAA(t *testing.T){','''TestMA1241MixedScanStockAA(t *testing.T){''')
pos='type ma1241Delayer struct'
j=src.index(pos)
src=src[:j]+'''var ma1241Mode,ma1241Actual,ma1241ActualPeak atomic.Int64
func ma1241Peak(p *atomic.Int64,n int64){for a:=p.Load();n>a;a=p.Load(){if p.CompareAndSwap(a,n){return}}}

'''+src[j:]
src=src.replace('for pair:=range 3 {for j:=range 3{','for pair:=range 7 {for j:=range 3{')
src=src.replace('ma1241ActualPeak.Store(0);ma1241ChargedPeak.Store(0)','ma1241ActualPeak.Store(0)')
src=src.replace('peak=%d charged=%d get=', 'peak=%d get=').replace('ma1241ActualPeak.Load(),ma1241ChargedPeak.Load(),done.Gets','ma1241ActualPeak.Load(),done.Gets')
assert 'for pair:=range 7' in src
assert 'ma1241Charged' not in src
(p/'src/ma1241_test.go').write_text(src)
