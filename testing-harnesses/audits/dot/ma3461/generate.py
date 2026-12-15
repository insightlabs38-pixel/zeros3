from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3454/generate.py'),str(a),str(b)],check=True)
stock=a.read_text()
p='func (m *authMigrator) candidates(i int, sk []uint64, windowed bool) []int {'
end='func (m *authMigrator) canUseDeltaBase('
i=stock.index(p);j=stock.index(end,i)
v=stock[i:j].replace(') candidates(',') ma3461StockCandidates(',1)
x='type cs struct'
assert v.count(x)==1
v=v.replace(x,'ma3461Track(len(score))\n    '+x)
s=b.read_text();i=s.index(p);j=s.index(end,i)
trial=s[i:j]
assert trial.count(x)==1
trial=trial.replace(p,p+'\n    if !ma3461Portfolio.Load(){return m.ma3461StockCandidates(i,sk,windowed)}')
trial=trial.replace(x,'ma3461Track(len(score))\n    '+x)
helper='''var ma3461Portfolio atomic.Bool
var ma3461Queries,ma3461Broad atomic.Int64

func ma3461Track(n int){
    ma3461Queries.Add(1)
    if n>=16{ma3461Broad.Add(1)}
}

'''
b.write_text(s[:i]+helper+v+trial+s[j:])
