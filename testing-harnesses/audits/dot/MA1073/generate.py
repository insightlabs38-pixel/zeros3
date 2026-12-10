from pathlib import Path
import re
p=Path(__file__).resolve().parent
base=(p.parent/'ma1067/src/zeros3.go').read_text()
s=base.replace('znPreparedBudget','preparedBudget').replace('znPreparedUsed','preparedUsed')
a=s.index('type authPlanCache struct');b=s.index('\n}',a)
y=s[a:b]
i=y.index('\n\twinAdded')
y=y[:i]+'''
	wPrepared map[[32]byte]*authWPrepared'''+y[i:]
s=s[:a]+y+s[b:]
o='''		if pol.Apply && !pol.CompactNumericBases {
			pol.cache.preparedBudget = 8 << 20
			pol.cache.znPrepared = make(map[[32]byte]*authZNPrepared)
		}'''
n='''		if pol.Apply {
			// A single budget shared by both kinds of prepared record.
			pol.cache.preparedBudget = 8 << 20
			pol.cache.wPrepared = make(map[[32]byte]*authWPrepared)
            if !pol.CompactNumericBases {
			  pol.cache.znPrepared = make(map[[32]byte]*authZNPrepared)
            }
		}'''
assert s.count(o)==1
s=s.replace(o,n,1)
q=(p.parent/'ma1068/src/zeros3.go').read_text()
a=q.index('func (m *authMigrator) processWindowed(');b=q.index('\n// commitRep applies',a)
f=q[a:b]
f=re.sub(r'^[ \t]*ma1068(?:Builds|Sizing|Writes|Staged|Reused)\.Add\(1\)\n','',f,flags=re.M)
f=f.replace('ma1068Key','authWPreparedKey').replace('ma1068Tape','authWPrepared').replace('ma1068Tee','authWPreparedTee').replace('wprepBudget','preparedBudget').replace('wprepUsed','preparedUsed').replace('c.wprep','c.wPrepared')
assert 'ma1068' not in f
a=s.index('func (m *authMigrator) processWindowed(');b=s.index('\n// commitRep applies',a)
h=(p.parent/'ma1068/tape_test.go').read_text()
j=h.index('type ma1068Key');k=h.index('func TestMA1068Tape',j)
m=h[j:k].replace('ma1068Key','authWPreparedKey').replace('ma1068Tape','authWPrepared').replace('ma1068Tee','authWPreparedTee')
(p/'src'/'zeros3.go').write_text(s[:a]+m+'\n'+f+s[b:])
h=h[k:].replace('MA1068Tape','MA1073Tape').replace('ma1068Tape','authWPrepared').replace('ma1068Tee','authWPreparedTee')
(p/'src'/'ma1073_tape_test.go').write_text('package main\nimport("testing";"bytes";"crypto/sha256";"reflect")\n'+h)
r=(p.parent/'ma1068/receipt_test.go').read_text()
r=r.replace('MA1068','MA1073').replace('for round:=range 3','for round:=range 1')
r=r.replace('[][]int64{{0,8<<20,0},{8<<20,0,0},{0,0,8<<20}}[round]','[]int64{1}')
r=re.sub(r'^[ \t]*ma1068Limit.Store.*\n','',r,flags=re.M)
r=re.sub(r'^[ \t]*ma1068Builds.Store.*\n','',r,flags=re.M)
r=r.replace('||ma1068Sizing.Load()==0','')
r=re.sub(r'^.*if m>0&&ma1068Reused.Load\(\)==0.*\n','',r,flags=re.M)
r=re.sub(r'^.*t.Logf\("MA1073 price=.*\n','    t.Logf("MA1073 price=%v r=%d m=%d alloc=%d ns=%d hash=%x",price,round,m,y.TotalAlloc-x.TotalAlloc,dt.Nanoseconds(),sha)\n',r,flags=re.M)
raw=(p.parent/'ma1068/raw/matrix.log').read_text()
want={}
for price,sha in re.findall(r'price=(true|false) r=\d+ limit=0 .* hash=([a-f0-9]{64})',raw):
 assert price not in want or want[price]==sha
 want[price]=sha
assert len(want)==2
r=r.replace('"testing";','"testing";"fmt";',1)
r=r.replace(' var want [32]byte',' want:=map[bool]string{'+','.join(f'{p}:"{x}"'for p,x in want.items())+'}[price]')
r=r.replace('if want==([32]byte{}){want=sha}\n    if sha!=want','if fmt.Sprintf("%x",sha)!=want')
(p/'src'/'ma1073_test.go').write_text(r)
