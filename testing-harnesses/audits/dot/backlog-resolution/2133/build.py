from pathlib import Path
import hashlib,difflib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (s *Store) CorpusStream(');b=s.index('func cpNames(',a);f=s[a:b]
g=f.replace('var at []int64\n\tflush :=','var at []int64\n\tvar queuedBytes int64\n\tbounded := q.Plan.Shuffle == "global"\n\tflush :=',1)
old='batch, at = batch[:0], at[:0]\n\t\treturn nil';assert g.count(old)==1;g=g.replace(old,'batch, at, queuedBytes = batch[:0], at[:0],0\n\t\treturn nil')
old='''\t\tif batch, at = append(batch, r), append(at, pos); len(batch) == cpAhead {
\t\t\treturn flush()
\t\t}'''
new='''\t\t// Keep a materialized batch near the existing page-span budget.
\t\t// A larger individual sample is still accepted and read alone.
\t\t// This is a scheduling bound, not a new limit on user data.
\t\tn:=int64(0)
\t\tif bounded { for _,p:=range r.parts { if p.n>=cpSpanMax-n { n=cpSpanMax;break }; n+=p.n } }
\t\tif bounded && len(batch)>0 && n>cpSpanMax-queuedBytes {
\t\t\tif err:=flush();err!=nil{return err}
\t\t}
\t\tbatch, at = append(batch,r), append(at,pos)
\t\tqueuedBytes+=n
\t\tif len(batch)==cpAhead || bounded && queuedBytes>=cpSpanMax {return flush()}'''
assert g.count(old)==1;g=g.replace(old,new)
t=s[:a]+g+s[b:]
stock='package main\nimport("context";"errors";"encoding/hex";"encoding/json";"archive/tar";"fmt";"io")\n'+f.replace('func (s *Store) CorpusStream(', 'func (s *Store) stockCorpusStream2133(',1)
d=Path(__file__).parent;(d/'candidate.go').write_text(t);(d/'stock_oracle_test.go').write_text(stock)
