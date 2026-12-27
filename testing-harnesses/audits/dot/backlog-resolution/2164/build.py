from pathlib import Path
import hashlib
p=Path('/tmp/zs-base219/zeros3.go');s=p.read_text();assert hashlib.sha256(s.encode()).hexdigest()=='f8b8e0af53b5e770a3e36fe67455d721fe5b37a4791f91b03f738bf3cfb62890'
a=s.index('func (p *arrayPlan) layout(');b=s.index('func arrayAligned(',a);f=s[a:b]
stock=f.replace('func (p *arrayPlan) layout(', 'func (p *arrayPlan) stockLayout2164(',1)
c=s.index('func (s *Store) ArrayChange(');e=s.index('const hookArrayPlanned',c)
other=s[c:e].replace('func (s *Store) ArrayChange(', 'func (s *Store) stockArrayChange2164(',1)
other=other.replace('if err := p.do(ctx, &x); err != nil {','node, err:=p.files.array(x.Path)\n\t\tif err!=nil{return false,err}\n\t\tif err := p.stockLayout2164(node,x.Layout); err != nil {',1)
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
    // Pure sharded shape growth: the stock edit visits every inner unit
    // in each intersecting outer shard, including its padded slots.
    // Missing outer shards contribute only virtual fill counters.
    sparseResize:=l.Shape!=nil&&l.Chunks==nil&&l.Inner==nil&&!l.Unshard&&len(l.Codecs)==0&&l.IndexAtStart==nil&&same&&a.chain.ab.shard!=nil&&b.chain.ab.shard!=nil&&slices.Equal(a.chunk,b.chunk)
    grows:=false
    grid:=make([]int64,len(b.shape)); inside:=make([]int64,len(b.shape));per:=make([]int64,len(b.shape));innerGrid:=make([]int64,len(b.shape))
    for i,v:=range b.shape{
        if v>a.shape[i]{grows=true}
        if v>math.MaxInt64-b.chunk[i]+1||a.shape[i]>math.MaxInt64-a.chunk[i]+1{sparseResize=false}
        if v>0{grid[i]=(v-1)/b.chunk[i]+1}
        per[i]=b.chunk[i]/srcUnit[i]
        if per[i]<=0||grid[i]>math.MaxInt64/per[i]{sparseResize=false;continue}
        innerGrid[i]=grid[i]*per[i]
        inside[i]=innerGrid[i]
        if v>a.shape[i]{inside[i]=a.shape[i]/srcUnit[i]}
    }
    total,in,nper:=arrayProd(innerGrid),arrayProd(inside),arrayProd(per)
    if total>=arrayProdMax||total>int64(math.MaxInt)||nper>=arrayProdMax{sparseResize=false}
    if sparseResize&&grows{
        present,e:=src.cells(b);if e!=nil{return e}
        omitted:=total-in
        within:=make([]int64,len(per))
        for _,c:=range present{
            valid:=true
            for i,v:=range c{
                if v>=grid[i]{valid=false;break}
                within[i]=max(0,min(per[i],inside[i]-v*per[i]))
            }
            if !valid{continue}
            omitted-=nper-arrayProd(within)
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
