from pathlib import Path
import hashlib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (p *arrayPlan) layout(');b=s.index('func arrayAligned(',a);f=s[a:b]
stock=f.replace('func (p *arrayPlan) layout(', 'func (p *arrayPlan) stockLayout2143(',1)
c=s.index('func (s *Store) ArrayChange(');e=s.index('const hookArrayPlanned',c)
other=s[c:e].replace('func (s *Store) ArrayChange(', 'func (s *Store) stockArrayChange2143(',1)
other=other.replace('if err := p.do(ctx, &x); err != nil {','node, err:=p.files.array(x.Path)\n\t\tif err!=nil{return false,err}\n\t\tif err := p.stockLayout2143(node,x.Layout); err != nil {',1)
# stock helper already declares err above; change var err redeclaration.
other=other.replace('var err error\n\t\tops, err = p.ops()','ops, err = p.ops()')
g=f
old='''err = b.cellsOf(whole, func(c []int64) error {'''
assert g.count(old)==1;g=g.replace(old,'''edit := func(c []int64) error {''',1)
old='''	})
	if err == nil {
		err = p.flushCells()
	}'''
new='''	}
    // A pure shrink with the same file/unit geometry never creates a
    // previously missing cell. The ordinary edit returns nil raw for
    // each absent cell, with no storage or counters changed. Enumerate
    // only actual old cells without walking the full logical grid.
    sparseShrink:=l.Shape!=nil&&l.Chunks==nil&&l.Inner==nil&&!l.Unshard&&len(l.Codecs)==0&&l.IndexAtStart==nil&&same&&slices.Equal(a.chunk,b.chunk)
    for i,v:=range b.shape{if v>a.shape[i]{sparseShrink=false}}
    if sparseShrink{
        for _,c:=range old{
            present:=true
            for i,v:=range c{if b.shape[i]==0||v>(b.shape[i]-1)/b.chunk[i]{present=false;break}}
            if present{if err=edit(c);err!=nil{break}}
        }
    }else{err=b.cellsOf(whole,edit)}
    if err == nil {
        err = p.flushCells()
    }'''
assert g.count(old)==1;g=g.replace(old,new,1)
d=Path(__file__).parent;(d/'candidate.go').write_text(s[:a]+g+s[b:]);(d/'stock_oracle_test.go').write_text('package main\nimport("context";"encoding/json";"encoding/hex";"cmp";"slices")\n'+stock+other)
