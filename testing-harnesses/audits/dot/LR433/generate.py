from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'lr432/src/lr432_test.go').read_text().replace('TestLR432PhaseSwitchCost','TestLR433BorrowIdleWindowReserve')
old='for round, order := range [3][3]int{{0, 1, 2}, {1, 2, 0}, {2, 0, 1}} {'
if old not in s: old='for round,order:=range [3][3]int{{0,1,2},{1,2,0},{2,0,1}}{'
assert s.count(old)==1
s=s.replace(old,'for round, order := range [4][4]int{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2}} {',1)
a='if policy == 1 {'
assert s.count(a)==1
s=s.replace(a,'if policy == 1 || policy == 3 {',1)
a='nSigned := 0'
assert s.count(a)==1
s=s.replace(a,'''if policy==3 {
 // Test-only oracle: no window-eligible requests occur in the metadata phase.
 // Keep the existing window state and borrow only nominal unused reserve.
 keep:=int64(1<<20)
 if !isWindow{keep=previous.Bytes}
 c.mu.Lock()
 c.max=total-keep
 c.evictLocked()
 c.mu.Unlock()
 }
 '''+a,1)
a='nSigned += 0'
anchor='after := l.s.WindowCacheStats()'
assert s.count(anchor)==1
s=s.replace(anchor,anchor+'''
 if policy==3&&!isWindow&&after.Bytes!=previous.Bytes{t.Fatal("borrowed phase grew decoded cache")}
 ''',1)
(p/'src/lr433_test.go').write_text(s)
