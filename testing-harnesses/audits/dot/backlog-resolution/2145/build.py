from pathlib import Path
import hashlib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (p *arrayPlan) layout(');b=s.index('func arrayAligned(',a);f=s[a:b]
stock=f.replace('func (p *arrayPlan) layout(', 'func (p *arrayPlan) stockLayout2145(',1)
c=s.index('func (s *Store) ArrayChange(');e=s.index('const hookArrayPlanned',c)
other=s[c:e].replace('func (s *Store) ArrayChange(', 'func (s *Store) stockArrayChange2145(',1)
other=other.replace('if err := p.do(ctx, &x); err != nil {','node, err:=p.files.array(x.Path)\n\t\tif err!=nil{return false,err}\n\t\tif err := p.stockLayout2145(node,x.Layout); err != nil {',1)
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
    // A shape-only regular array growth needs to examine only actual
    // cells visible in the new grid, including previously out-of-grid
    // files that could otherwise reappear. Preserve the ordinary
    // virtual-fill report by counting omitted outside-old cells.
    sparseResize:=l.Shape!=nil&&l.Chunks==nil&&l.Inner==nil&&!l.Unshard&&len(l.Codecs)==0&&l.IndexAtStart==nil&&same&&a.chain.ab.shard==nil&&b.chain.ab.shard==nil&&slices.Equal(a.chunk,b.chunk)
    grows:=false
    grid:=make([]int64,len(b.shape)); insideGrid:=make([]int64,len(b.shape))
    for i,v:=range b.shape{
        if v>a.shape[i]{grows=true}
        if v>math.MaxInt64-b.chunk[i]+1||a.shape[i]>math.MaxInt64-a.chunk[i]+1{sparseResize=false}
        if v>0 {grid[i]=(v-1)/b.chunk[i]+1}
        insideGrid[i]=grid[i]
        if v>a.shape[i]{insideGrid[i]=a.shape[i]/b.chunk[i]}
    }
    total,in:=arrayProd(grid),arrayProd(insideGrid)
    if total>=arrayProdMax||total>int64(math.MaxInt){sparseResize=false}
    if sparseResize&&grows{
        present,e:=src.cells(b)
        if e!=nil{return e}
        omitted:=total-in
        for _,c:=range present{
            valid,within:=true,true
            for i,v:=range c{
                if v>=grid[i]{valid=false;break}
                if v>=insideGrid[i]{within=false}
            }
            if !valid{continue}
            if !within{omitted--}
            if err=edit(c);err!=nil{break}
        }
        if err==nil{
            if omitted<0||omitted>int64(math.MaxInt-p.res.Emptied){return arrayErr("layout: virtual fill count")}
            p.res.Emptied+=int(omitted)
        }
    }else{err=b.cellsOf(whole,edit)}
    if err == nil {
        err = p.flushCells()
    }'''
assert g.count(old)==1;g=g.replace(old,new,1)
d=Path(__file__).parent;(d/'candidate.go').write_text(s[:a]+g+s[b:]);(d/'stock_oracle_test.go').write_text('package main\nimport("context";"encoding/json";"encoding/hex";"cmp";"slices")\n'+stock+other)
