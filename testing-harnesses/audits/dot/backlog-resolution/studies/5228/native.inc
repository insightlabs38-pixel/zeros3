// ftPlanMemo exists only for one observational lifecycle plan. Unlike
// retainRootsIn, the plan never authorizes a removal. A native tree root
// deletion can change legacy origin availability without publishing a root.
type ftPlanEpoch struct{ published, removed uint64 }
type ftPlanMemoKey struct { tree string; gen uint64; commit [32]byte }
type ftPlanMemo struct {
 epoch ftPlanEpoch
 lines map[ftPlanMemoKey]ftLineage
 charge int64
}
func(s *Store) ftPlanEpochNow()ftPlanEpoch{
 s.vols.mu.Lock();defer s.vols.mu.Unlock()
 return ftPlanEpoch{s.vols.published,s.vols.treeRemoved}
}
func(m *ftPlanMemo) reset(e ftPlanEpoch){m.epoch=e;m.lines=map[ftPlanMemoKey]ftLineage{};m.charge=0}
func(m *ftPlanMemo) put(k ftPlanMemoKey,l ftLineage){
 // Charge map entries conservatively. Memo is an optimization, not an
 // admission requirement; a large observation continues without caching.
 const maxCharge=16<<20
 n:=int64(len(l))*160+int64(len(k.tree))+128
 if n>maxCharge-m.charge{return}
 m.lines[k]=l;m.charge+=n
}
func(s *Store) ftHoldsPlan(id string,c *ftHeads,m *ftPlanMemo)(map[uint64]string,error){
 if m==nil||s.sharedOpen||s.bundles!=nil{return s.ftHoldsIn(id,c)}
 e:=s.ftPlanEpochNow();if m.lines==nil||m.epoch!=e{m.reset(e)}
 out,err:=s.ftHoldsInMemo(id,c,m)
 if now:=s.ftPlanEpochNow();now!=e{
  m.reset(now)
  return s.ftHoldsIn(id,c)
 }
 return out,err
}
