from pathlib import Path
p=Path(__file__).resolve().parent
t=(p.parent/'ma1294/src/ma1294_test.go').read_text().replace('ma1294','ma1297').replace('MA1294ProjectedPruneDirect','MA1297CommonHistoryCursor')
t=t.replace('"bytes"','"bytes"\n"encoding/hex"\n"strings"')
a='func (s *Store) ma1297Plan'
i=t.index(a)
t=t[:i]+(p/'cursor.go.txt').read_text()+'''
func ma1297FullCosts(t *testing.T,name string,g *nsGen,rows [][]byte){
 if g==nil || len(rows)==0{t.Fatal("missing captured raw history")}
 for pair:=range 5{for slot:=range 2{
   mode:=(pair+slot)%2
   runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a)
   start:=time.Now();decoded:=0
   for range 8{
     for _,row:=range rows{
       var got []*historyVersionEntry
       var e error
       if mode==0{got,e=g.decodeHistory(row)}else{got,e=g.ma1297ReifyAll(row)}
       mustOK(t,e);decoded+=len(got)
     }
   }
   elapsed:=time.Since(start);runtime.ReadMemStats(&b)
   t.Logf("full_dist=%s pair=%d mode=%d rows=%d versions=%d wall=%d alloc=%d mallocs=%d",name,pair,mode,len(rows),decoded,elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
 }}
}
'''+t[i:]
a='if mode == 4 && view.from < 0 && gen != nil {'
assert t.count(a)==1
t=t.replace(a,'''if mode == 5 && view.from < 0 && gen != nil {
     before:=len(res.Versions)
     next,n,ordered,e:=ma1297Shared(res.Versions,view.payload,gen.strs,opt.Bucket,view.key[len(opt.Bucket)+1:],opt.KeepLast,cutoff)
     if e!=nil{return base,s.nsFailed(e)}
     res.Versions=next
     if ordered{
       res.KeysMatched++;res.HistoricalExamined+=n
       for _,row:=range next[before:]{res.SelectedLogicalBytes+=row.Size}
       continue
     }
   }
   '''+a)
a='r, err = s.ma1297Plan(lane.o, mode+2)'
assert t.count(a)==1
t=t.replace(a,'r, err = s.ma1297Plan(lane.o, mode+3)')
a='release()\n\t\t\t\t}'
assert t.count(a)==1
t=t.replace(a,'''var samples [][]byte
         var pinned *nsGen
         for {
           expected,e:=v.value();mustOK(t,e)
           if v.from<0 {
             g:=v.base.t.g
             out,e:=g.ma1297ReifyAll(v.payload);mustOK(t,e)
             if !reflect.DeepEqual(expected,out){release();t.Fatal("shared reification changed")}
             if len(samples)<64 {pinned=g;samples=append(samples,bytes.Clone(v.payload))}
           }
           if !v.next(){break}
         }
         mustOK(t,v.err)
         ma1297FullCosts(t,dist.name,pinned,samples)
         release()
        }''')
(p/'src/ma1297_test.go').write_text(t)
