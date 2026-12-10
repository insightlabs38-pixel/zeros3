from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent/'lr426/src'
s=(q/'lr426_test.go').read_text()
s=s.replace('TestLR426FixedBudget','TestLR428NoEligibleReplay')
a=s.index('v := b8Tree');b=s.index('l.s.rep.hardCodecs.Store(true)',a)
s=s[:a]+s[b:]
a=s.index('for _, regime := range')
b=s.index('for r, order := range',a)
s=s[:a]+'for _, regime := range []string{"metadata-only"} {\n'+s[b:]
a=s.index('roots, recipes, nw :=')
b=s.index('for i, x := range aux',a)
s=s[:a]+'roots, recipes := 12, 18\n'+s[b:]
a=s.index('for j := 0; j < nw; j++')
b=s.index('c.mu.Lock()',a)
s=s[:a]+s[b:]
s=s.replace('if ws == 0 && win.Hits != 0 || ws != 0 && win.Hits == 0 {','if win.Hits != 0 || win.Misses != 0 || win.Bytes != 0 {')
assert 'gzipNames' not in s and 'nw' not in s
(p/'src/lr428_test.go').write_text(s)
