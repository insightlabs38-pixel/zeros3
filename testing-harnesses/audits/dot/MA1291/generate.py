from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1289/src/ma1289_test.go').read_text().replace('ma1289','ma1291').replace('MA1289HistoryPlan','MA1291ProjectedPrune')
t=t.replace('"bytes"','"bytes"\n "crypto/sha256"\n "encoding/binary"')
a='func (s *Store) ma1291Plan'
i=t.index(a); t=t[:i]+(p/'project.go.txt').read_text()+"\n"+t[i:]
a='view, release, err := s.nsHistoryView(lo)'
assert t.count(a)==1
t=t.replace(a,'gen:=s.ns.gen\n  '+a)
a='for view.next() && bytes.HasPrefix(view.key, prefix) {'
assert t.count(a)==1
t=t.replace(a,a+'''
    if mode==3 && view.from<0 && gen!=nil {
      key:=string(view.key[len(opt.Bucket)+1:])
      selected,n,ordered,e:=ma1291Project(view.payload,gen.strs,opt.Bucket,key,opt.KeepLast,cutoff)
      if e!=nil{return base,s.nsFailed(e)}
      if ordered {
        res.KeysMatched++;res.HistoricalExamined+=n
        for _,row:=range selected{res.SelectedLogicalBytes+=row.Size}
        res.Versions=append(res.Versions,selected...)
        continue
      }
    }
''')
a='r, err = s.ma1291Plan(lane.o, mode)'
assert t.count(a)==1
t=t.replace(a,'r, err = s.ma1291Plan(lane.o, mode+1)')
(p/'src/ma1291_test.go').write_text(t)
