from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'recovery-df6970/src/zeros3.go').read_text()
a=s.index('func selectPruneVersions(')
b=s.index('// buildPruneFrames',a)
g=s[a:b]
g=g.replace('func selectPruneVersions(entries','func ma1289Select(entries',1)
a=g.index('sorted := append')
b=g.index('var out',a)
g=g[:a]+'''eligible:=len(entries)
 if keepLast!=nil {eligible=max(0,eligible-*keepLast)}
 if eligible==0{return nil}
 sorted:=entries
 for i:=1;i<len(entries);i++ {
   if entries[i-1].seq>=entries[i].seq {
     sorted=append([]*historyVersionEntry(nil),entries...)
     sort.Slice(sorted,func(i,j int)bool{return sorted[i].seq<sorted[j].seq})
     break
   }
 }
 if cutoff==nil{return append([]*historyVersionEntry(nil),sorted[:eligible]...)}
 '''+g[b:]
g=g.replace('func (s *Store) PlanHistoryPrune(opt historyPruneOptions)', 'func (s *Store) ma1289Plan(opt historyPruneOptions, mode int)')
a=g.index('snap, err := s.historyRows')
b=g.index('res.KeysMatched++',a)
g=g[:a]+'''base:=res
 consume:=func(key string,entries []*historyVersionEntry){
 '''+g[b:]
g=g.replace('selectPruneVersions(entries, opt.KeepLast, cutoff)','ma1289Select(entries,opt.KeepLast,cutoff)')
a='\n\tres.HistoricalSelected = len(res.Versions)'
b='''
 if mode==1 {
   snap,err:=s.historyRows(opt.Bucket,opt.Prefix,opt.Key)
   if err!=nil{return base,err}
   for _,key:=range slices.Sorted(maps.Keys(snap)){consume(key,snap[key])}
 }else if opt.Key!=""{
   s.mu.Lock();l,err:=s.histFind(opt.Bucket,opt.Key);s.mu.Unlock()
   if err!=nil{return base,err}
   if len(l)>0{consume(opt.Key,l)}
 }else{
   lo:=nsKey(opt.Bucket,opt.Prefix)
   s.mu.Lock();view,release,err:=s.nsHistoryView(lo);s.mu.Unlock()
   if err!=nil{return base,err};defer release()
   prefix:=[]byte(lo)
   for view.next() && bytes.HasPrefix(view.key,prefix){
      l,err:=view.value()
      if err!=nil{return base,s.nsFailed(err)}
      consume(string(view.key[len(opt.Bucket)+1:]),l)
   }
   if view.err!=nil{return base,s.nsFailed(view.err)}
 }
'''
assert g.count(a)==1
g=g.replace(a,b+a)
t=(p/'fixture.go.txt').read_text().replace('// INSERT SELECTORS',g)
(p/'src/ma1289_test.go').write_text(t)
