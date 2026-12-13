#!/usr/bin/env python3
from pathlib import Path
import sys
a,b=sys.argv[1:]
s=Path(a).read_text()
p=s.index("func (s *Store) maintSwap(")
q=s.index('\n}\n',p)+3
f=s[p:q]
lo=f.index('\tvar idx []int32\n\ts.retire.mu.Lock()')
hi=f.index('\ts.retire.mu.Unlock()',lo)
loop=f[lo:hi].replace('\ts.retire.mu.Lock()\n','').replace('carry.doomed','doomed').replace('s.retire.m','retired.m')
f=f[:lo]+'''	s.retire.mu.Lock()
	idx := st.ma2826RetireOrdinals(&s.retire, carry.doomed)
'''+f[hi:]
# Existing lock ownership and slot order remain unchanged outside this helper.
new='''
func (st *packState) ma2826RetireOrdinals(retired *retireSet, doomed []packUsage) []int32 {
	if !ma2826Inverted {
		return st.ma2826StockOrdinals(retired,doomed)
	}
	type target struct {tier tier; id string}
	targets:=make(map[target]struct{},len(doomed))
	for _,u:=range doomed {
		e:=retired.m[[2]string{u.Tier,u.ID}]
		if e==nil {continue}
		targets[target{u.tier,u.ID}]=struct{}{}
		e.swapped=true
	}
	if len(targets)==0{return nil}
	var idx []int32
	for i:=range st.packs {
		p:=&st.packs[i]
		if _,ok:=targets[target{p.tier,p.id}];ok && !st.isGone(uint32(i)){
			idx=append(idx,int32(i))
		}
	}
	return idx
}
var ma2826Inverted=os.Getenv("MA2826_MODE")=="indexed"

func (st *packState) ma2826StockOrdinals(retired *retireSet, doomed []packUsage) []int32 {
'''+loop+'''	return idx
}
'''
Path(b).write_text(s[:p]+f+'\n'+new+s[q:])
