from pathlib import Path
import hashlib,difflib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (g *cpGen) walk(');b=s.index('// flushed lets',a);f=s[a:b]
w=f.index('\tcase "window":');v=f[w:]
old='''\t\t\tfor k, l := range ls {
\t\t\t\tg.spansOf(int(win[k].at), l)
\t\t\t}
''';assert v.count(old)==1;v=v.replace(old,'',1)
old='''\t\t\tcpSortKeyed(all)
\t\t\tfor _, x := range all {'''
new='''\t\t\tcpSortKeyed(all)
\t\t\t// Compute the exact emitted subset in its existing shuffled
\t\t\t// window order before admitting page spans. Whole windows
\t\t\t// retain the ordinary complete-page geometry.
\t\t\tif plan.Split==""&&world==1&&j>=from&&(count<0||j<from+count&&int64(len(all))<=from+count-j){
\t\t\t\tfor k,l:=range ls{g.spansOf(int(win[k].at),l)}
\t\t\t}else{
\t\t\t\tselected:=map[int][]*cpRec{}
\t\t\t\tk:=j
\t\t\t\tfor _,x:=range all{
\t\t\t\t\tif k%world==rank&&k/world>=from{
\t\t\t\t\t\tif count>=0&&k/world>=from+count{break}
\t\t\t\t\t\tselected[x.rec.page]=append(selected[x.rec.page],x.rec)
\t\t\t\t\t}
\t\t\t\t\tk++
\t\t\t\t}
\t\t\t\tfor _,x:=range win{if l:=selected[int(x.at)];len(l)>0{g.spansOf(int(x.at),l)}}
\t\t\t}
\t\t\tfor _, x := range all {'''
assert v.count(old)==1;v=v.replace(old,new,1)
t=s[:a]+f[:w]+v+s[b:]
c=s.index('func (s *Store) CorpusStream(');e=s.index('func cpNames(',c)
stock='package main\nimport("context";"errors";"cmp";"encoding/hex";"encoding/json";"archive/tar";"fmt";"io")\n'+f.replace('func (g *cpGen) walk(', 'func (g *cpGen) stockWalk2128(',1)+s[c:e].replace('func (s *Store) CorpusStream(', 'func (s *Store) stockCorpusStream2128(',1).replace('g.walk(', 'g.stockWalk2128(')
d=Path(__file__).parent;(d/'candidate.go').write_text(t);(d/'stock_oracle_test.go').write_text(stock)
