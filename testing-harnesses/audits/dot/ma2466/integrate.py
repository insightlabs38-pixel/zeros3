from pathlib import Path
import sys
p=Path(sys.argv[1]);q=Path(sys.argv[2]).read_text()
raw=p.read_text()
a=raw.index('func planWhole(');b=raw.index('\ntype wholeFarEnt',a)
x=q.index('func ma2463Flat(');y=q.index('\ntype wholeFarEnt',x)
old=raw[a:b]
new=q[x:y].replace('func ma2463Flat(', 'func planWhole(',1)
Path(sys.argv[3]).write_text(raw[:a]+new+raw[b:])
probe='''
var ma2466Mode int
var ma2466PlanNS int64
func planWhole(tbl *digestTable, ms []wholeMember, at []packLoc, budget int64) *wholePlan {
 t:=time.Now()
 var p *wholePlan
 if ma2466Mode<2 {p=ma2466Stock(tbl,ms,at,budget)}else{p=ma2466Flat(tbl,ms,at,budget)}
 ma2466PlanNS=time.Since(t).Nanoseconds()
 return p
}
'''
p.write_text(raw[:a]+old.replace('func planWhole(','func ma2466Stock(',1)+new.replace('func planWhole(', 'func ma2466Flat(',1)+probe+raw[b:])
