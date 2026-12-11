from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma1298/src/zeros3.go').read_text()
i=s.index('func (s *Store) PlanHistoryPrune(')
j=s.index('// buildPruneFrames groups',i)
candidate=s[i:j].replace('PlanHistoryPrune(opt historyPruneOptions)','ma1319Plan(opt historyPruneOptions,mode int)',1)
a='consume := func(key string, entries []*historyVersionEntry) {'
assert candidate.count(a)==1
candidate=candidate.replace(a,'consume := func(key string,keyBytes []byte,entries []*historyVersionEntry){')
a='for _, e := range selectPruneVersions(entries, opt.KeepLast, cutoff) {'
assert candidate.count(a)==1
candidate=candidate.replace(a,'''var selected []*historyVersionEntry
  if mode==1{
    selected=selectPruneVersions(entries,opt.KeepLast,cutoff)
  }else{
    selected=ma1319Prefix(entries,opt.KeepLast)
  }
  for _,e:=range selected{
    if mode==2 && cutoff!=nil && !e.archivedAt.Before(*cutoff){continue}
    if key=="" {key=string(keyBytes)}
''')
candidate=candidate.replace('consume(opt.Key, l)','consume(opt.Key,nil,l)').replace('consume(string(view.key[len(opt.Bucket)+1:]), l)','consume("",view.key[len(opt.Bucket)+1:],l)')
prefix='''// ma1319Prefix borrows only the eligible ordered rows. The same
// legacy sort is retained if a shared history does not ascend.
func ma1319Prefix(entries []*historyVersionEntry,keep *int)[]*historyVersionEntry{
 n:=len(entries)
 if keep!=nil{n=max(0,n-*keep)}
 if n==0{return nil}
 sorted:=entries
 for i:=1;i<len(entries);i++{
  if entries[i-1].seq>=entries[i].seq{
   sorted=append([]*historyVersionEntry(nil),entries...)
   sort.Slice(sorted,func(i,j int)bool{return sorted[i].seq<sorted[j].seq})
   break
  }
 }
 return sorted[:n]
}
'''
t=(p.parent/'ma1304/src/ma1304_test.go').read_text().replace('ma1304','ma1319').replace('MA1304LargerCheckpointPrune','MA1319LazyOverlayPrune')
i=t.index('func ma1319Names(')
t=t[:i]+prefix+'\n'+candidate+'\n'+t[i:]
a='{"wide-4096", 4096, 3}'
assert t.count(a)==1
t=t.replace(a,a+',{"deep",56,20},{"curl-names",256,10}')
t=t.replace('slot := range 2','slot := range 3').replace('(pair + slot) % 2','(pair + slot) % 3')
a='w, e := s.ma1298ReferencePlan(lane.o)'
assert t.count(a)==1
t=t.replace(a,'w, e := s.PlanHistoryPrune(lane.o)')
a='r, err = s.ma1298ReferencePlan(lane.o)'
b='r, err = s.PlanHistoryPrune(lane.o)'
assert t.count(a)==1 and t.count(b)==1
t=t.replace(b,'r, err = s.ma1319Plan(lane.o,mode)').replace(a,b)
(p/'src/ma1319_test.go').write_text(t)
