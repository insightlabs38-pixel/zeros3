from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1163/src/zeros3.go').read_text()
for name in ('ma1163StockFast','ma1163StockJSON'):
 a=s.index('func '+name+'(')
 b=s.index('\n}',a)+2
 s=s[:a]+s[b:]
old='''if !ma1163Mode.Load() {
				p, err = ma1163StockJSON(rec.payload, s.replayIn)
			} else if len(rec.payload) >= 640 {'''
assert s.count(old)==1
s=s.replace(old,'if len(rec.payload) >= 640 {',1)
assert 'ma1163' not in s
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1163/src/ma1163_test.go').read_text().replace('MA1163','MA1164')
t=t.replace('"sync/atomic"','').replace('var ma1163Mode atomic.Bool','').replace('defer ma1163Mode.Store(false)','').replace('ma1163Mode.Store(candidate)','')
old='for round, order := range [6][2]bool{{false, true}, {true, false}, {false, true}, {true, false}, {false, true}, {true, false}} {'
assert t.count(old)==1
t=t.replace(old,'for round := 0;round<6;round++ {',1)
old='for _, candidate := range order {'
assert t.count(old)==1
t=t.replace(old,'{',1).replace('t.Fatal("namespace or history replay differs", candidate)','t.Fatal("namespace or history replay differs")')
t=t.replace(' variant=%v','').replace('n, long, round, candidate, dt.Nanoseconds()','n, long, round, dt.Nanoseconds()')
assert 'candidate' not in t and 'ma1163' not in t
(p/'src/ma1164_test.go').write_text(t)
