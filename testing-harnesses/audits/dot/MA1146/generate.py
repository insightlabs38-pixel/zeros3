from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1143/src/zeros3.go').read_text()
s=s.replace('ma1143Reserve.Load()','ma1146Mode.Load()&1!=0').replace('ma1143ReadKnown','ma1146ReadKnown')
p1144=(r/'ma1144/src/parse.go').read_text()
a=p1144.index('func ma1144MinWidth(');b=p1144.index('\n}',a)+2
width=p1144[a:b].replace('ma1144','ma1146')
a=p1144.index('func ma1144Fused(');b=p1144.index('\n}',a)+2
fused=p1144[a:b].replace('ma1144','ma1146')
key='func parseRepDesc(b []byte) (*repDesc, int, error) {'
assert s.count(key)==1
s=s.replace(key,width+'\n\n'+fused+'\n\n'+key+'\n if ma1146Mode.Load()&2!=0{return ma1146Fused(b)}',1)
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1143/src/ma1143_test.go').read_text().replace('ma1143','ma1146').replace('MA1143','MA1146')
t=t.replace('var ma1146Reserve atomic.Bool','var ma1146Mode atomic.Int32')
t=t.replace('defer ma1146Reserve.Store(false)','defer ma1146Mode.Store(0)')
old='[6][2]bool{{false, true}, {true, false}, {false, true}, {true, false}, {false, true}, {true, false}}'
assert t.count(old)==1
t=t.replace(old,'[8][4]int32{{0,1,2,3},{1,2,3,0},{2,3,0,1},{3,0,1,2},{3,2,1,0},{2,1,0,3},{1,0,3,2},{0,3,2,1}}')
t=t.replace('ma1146Reserve.Store(v)','ma1146Mode.Store(v)').replace('variant=%v','variant=%d')
(p/'src/ma1146_test.go').write_text(t)
