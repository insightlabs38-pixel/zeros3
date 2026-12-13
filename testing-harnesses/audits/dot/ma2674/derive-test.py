from pathlib import Path
import sys
previous=Path(sys.argv[1]).read_text()
a=previous.index('func newProjectionTree(')
b=previous.index('func (t *projectionTree) root()',a)
known=previous[a:b].replace('func newProjectionTree(','func ma2674GuessedNew(')
Path(sys.argv[2]).write_text('package main\nimport("cmp";"slices")\n'+known)
p=Path(sys.argv[3]).read_text()
p=p.replace('ma2671','ma2674').replace('MA2671','MA2674')
p=p.replace('ma2674Dense','ma2671Dense').replace('ma2674TinyNew','ma2671TinyNew')
p=p.replace('root:=stock.root()', '''guess,e:=ma2674GuessedNew(boundary,rows);if e!=nil{b.Fatal(e)}
 root:=stock.root()''') if 'root:=stock.root()' in p else p.replace('root := stock.root()', '''guess,e:=ma2674GuessedNew(boundary,rows);if e!=nil{b.Fatal(e)}
 root := stock.root()''')
p=p.replace('bank.root() != root || tiny.root() != root', 'bank.root() != root || tiny.root() != root || guess.root() != root')
at=p.index('return root, []struct')
p=p[:at]+'''gs:=&projectionCacheEntry{tree:guess,bucketExists:true}
	'''+p[at:]
p=p.replace('{"banked",', '{"occupancy",',1)
anchor='{"tiny-only",'
at=p.index(anchor)
p=p[:at]+'''{"guessed",func()(any,error){return ma2674GuessedNew(boundary,rows)},func(q byte,d []byte)([]byte,error){return projectionQuery(gs,q,d)}},
        '''+p[at:]
Path(sys.argv[4]).write_text(p)
