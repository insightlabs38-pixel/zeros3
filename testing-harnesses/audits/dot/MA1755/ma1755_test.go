package main
import(
 "cmp"
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)
func TestMA1755GroupedCompactionSelection(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT,oldLive:=agWanted,agTargetBytes,agCompactLive
 agWanted,agTargetBytes=true,512
 defer func(){agWanted,agTargetBytes,agCompactLive,ma1755Filter=old,oldT,oldLive,false}()
 l:=newAuthLab(t);defer l.close()
 names:=make([]string,0,576)
 for i:=range 576{
  k:=fmt.Sprintf("pin-%04d",i)
  names=append(names,k);l.put(k,b5Text(uint64(i+300),12<<10))
  _,m,e:=l.s.HeadObject("b",k);mustOK(t,e)
  d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  mustOK(t,l.s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
 }
 x:=&l.s.auth.ag
 for stage:=range 3{
  agCompactLive=[]float64{.30,.55,.75}[stage]
  if stage>0{
   lo,hi:=0,len(names)/16
   if stage==2{lo,hi=hi,len(names)*3/4}
   for _,k:=range names[lo:hi]{
    d,e:=decodeHexSHA256(l.man(k).ObjectSHA256);mustOK(t,e)
    mustOK(t,l.s.DeleteObject("b",k));delete(l.want,k)
    mustOK(t,l.s.authRetire(d))
   }
  }
  mustOK(t,l.s.agRefresh());x.mu.RLock()
  if len(x.groups)<64{x.mu.RUnlock();t.Fatalf("not enough actual groups: %d",len(x.groups))}
  expected,damaged:=ma1755Victims(x.groups,false)
  if stage==0 && len(expected)!=0{x.mu.RUnlock();t.Fatalf("unexpected healthy victim count %d",len(expected))}
  if stage!=0 && len(expected)==0{x.mu.RUnlock();t.Fatal("retirement did not populate selection")}
  for pair:=range 9{for step:=range 2{
   arm:=(pair+step)%2
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);ts:=time.Now()
   var got []*agGroup;var bad int
   for range 32{
    got,bad=ma1755Victims(x.groups,arm==1)
    if arm==1{slices.SortFunc(got,func(a,b *agGroup)int{return cmp.Compare(a.seq,b.seq)})}
   }
   ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
   if bad!=damaged||!slices.Equal(got,expected){x.mu.RUnlock();t.Fatal("victim sequence differed")}
   t.Logf("MA1755 row stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d groups=%d victims=%d",stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,len(x.groups),len(got))
  }}
  x.mu.RUnlock()
 }
 ma1755Filter=true
 _,e:=l.s.agCompact(false);mustOK(t,e)
 l.close();l.open();l.exact("group compaction preserves live and readable objects")
}
