from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
i=s.index('func (store *Store) gcOffline(apply bool)')
a=s.index('live := rr.liveSet()',i)
b=s.index('res.Applied = apply',a)
g='func (store *Store) ma1301CollectReadOnly(rr reachabilityResult)(GCResult,error){\n'+s[a:b]+'return res,nil\n}\n'
assert 'os.Remove(' not in g and 'apply' not in g
t=(p/'fixture.go.txt').read_text().replace('// INSERT SHARED GC ANALYSIS',g)
(p/'src/ma1301_test.go').write_text(t)
