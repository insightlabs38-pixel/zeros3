from pathlib import Path
import hashlib,difflib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (g *cpGen) walk(');b=s.index('// flushed lets',a)
f=s[a:b];old='\t\t\tg.spansOf(i, l)\n\t\t\tfor _, r := range l {'
new='''\t\t\t// A canonical query may name only a small interval or a selected
\t\t\t// rank. The page span cache must cover those records, not every
\t\t\t// record on the page. Keep the ordinary whole-page hot path.
\t\t\tif plan.Split == "" && world == 1 && j >= from &&
\t\t\t\t(count < 0 || j < from+count && int64(len(l)) <= from+count-j) {
\t\t\t\tg.spansOf(i,l)
\t\t\t} else {
\t\t\t\tvar selected []*cpRec
\t\t\t\tk:=j
\t\t\t\tfor _,r:=range l {
\t\t\t\t\tif !inSplit(r){continue}
\t\t\t\t\tif k%world==rank && k/world>=from{
\t\t\t\t\t\tif count>=0 && k/world>=from+count{break}
\t\t\t\t\t\tselected=append(selected,r)
\t\t\t\t\t}
\t\t\t\t\tk++
\t\t\t\t}
\t\t\t\tg.spansOf(i,selected)
\t\t\t}
\t\t\tfor _, r := range l {'''
assert f.count(old)==1
t=s[:a]+f.replace(old,new)+s[b:]
c=s.index('func (s *Store) CorpusStream(');e=s.index('func cpNames(',c)
stock='package main\nimport("context";"errors";"cmp";"encoding/hex";"encoding/json";"archive/tar";"fmt";"io")\n'+f.replace('func (g *cpGen) walk(', 'func (g *cpGen) stockWalk2114(',1)+s[c:e].replace('func (s *Store) CorpusStream(', 'func (s *Store) stockCorpusStream2114(',1).replace('g.walk(', 'g.stockWalk2114(')
d=Path(__file__).parent;(d/'candidate.go').write_text(t);(d/'stock_oracle_test.go').write_text(stock)
