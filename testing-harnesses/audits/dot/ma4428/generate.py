from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:]);s=src.read_text()
i=s.index('func (s *Store) maintSelectPlacement(')
p=s.index('\n\tvar order []int32',i);q=s.index('\n\tcompact :=',p)
old=s[p:q]
stock='func placementSelectionOrder(st *packState, known map[[2]string]bool, chosen map[int32]bool) []int32 {\n'+old.replace('ep.packs0','known')+'\nreturn order\n}\n'
new='''
	order, preordered := s.placementOrders(st, ep.packs0, chosen, tg)
'''
s=s[:p]+new.rstrip()+s[q:]
s=s.replace('classes := s.placeClasses(st, order, tg, pr)','''classes := s.placeClasses(st, order, tg, pr)
	if s.place!=nil && s.place.st==st {
		s.place.ordering = preordered
	}''',1)
x='cls map[int32]packClass\n}'
assert s.count(x)==1
s=s.replace(x,'cls map[int32]packClass\n ordering *placementPreOrder\n}')
i=s.index('// maintSelectPlacement appends')
s=s[:i]+stock+'''
// placementPreOrder is owned by the existing placement cache and describes
// only sealed, non-retired slots of that immutable snapshot. All epoch and
// preselected-pack filters are applied again, even when the order is reused.
type placementPreOrder struct {
	slots []int32
	ambiguous bool
}

func (s *Store) placementOrders(st *packState,known map[[2]string]bool,chosen map[int32]bool,tg *tierTargets)([]int32,*placementPreOrder){
	var cur *placementPreOrder
	if c:=s.place;c!=nil&&c.st==st&&c.g==tg.g&&c.g==s.graph {
		cur=c.ordering
	}
	if cur==nil && tg.g!=nil && tg.g==s.graph && len(st.packs)>=256 &&
		len(known)>=len(st.packs)/2 && len(chosen)<=len(st.packs)/8 {
		cur=&placementPreOrder{}
		for i,p:=range st.packs{if !p.open&&!st.isGone(uint32(i)){cur.slots=append(cur.slots,int32(i))}}
		order:=func(a,b int32) int {return cmp.Or(cmp.Compare(st.packs[a].tier,st.packs[b].tier),cmp.Compare(st.packs[a].id,st.packs[b].id))}
		slices.SortFunc(cur.slots,order)
		for j:=1;j<len(cur.slots);j++{
			if order(cur.slots[j-1],cur.slots[j])==0{cur.slots=nil;cur.ambiguous=true;break}
		}
	}
	if cur==nil||cur.ambiguous{return placementSelectionOrder(st,known,chosen),cur}
	var keep []int32
	borrow:=true
	for j,i:=range cur.slots {
		p:=&st.packs[i]
		if !chosen[i]&&known[[2]string{p.tier.String(),p.id}]{
			if !borrow{keep=append(keep,i)}
		}else if borrow{
			borrow=false
			if j!=0{keep=append(keep,cur.slots[:j]...)}
		}
	}
	if borrow{return cur.slots,cur}
	return keep,cur
}

'''+s[i:]
dst.write_text(s)
