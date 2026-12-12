package main

import(
 "fmt"
 "reflect"
 "runtime"
 "testing"
 "time"
)

func ma1762StockStatus(s *Store) (AuthStatus,error) {
 st:=AuthStatus{ByForm:map[string]int{},AdmissionTiers:make(map[string]authorityAdmissionTier,len(authTierLimits))}
 for name,limit:=range authTierLimits{st.AdmissionTiers[name]=authorityAdmissionTier{limit.Replay,limit.Amp,limit.Depth,limit.Mem,limit.Hard}}
 s.formatMu.Lock();st.FormatVersion=s.format.StoreFormatVersion;s.formatMu.Unlock()
 files,e:=s.authFiles()
 if e!=nil{return st,e}
 for _,d:=range files{
  st.RecordBytes+=s.authRecordBytes(d)
  rec,e:=s.authLoad(d)
  if e!=nil{return st,e}
  if rec==nil{return st,fmt.Errorf("healthy fixture unexpectedly lost its record")}
  st.Records++;st.ByForm[[...]string{"","pin","rep","delta"}[rec.Form]]++
  st.MaxDepth=max(st.MaxDepth,int(rec.Depth))
 }
 return st,nil
}


func TestMA1763GroupedStatusScaleHoldout(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 agWanted,agTargetBytes=true,64<<10
 defer func(){agWanted,agTargetBytes=old,oldT}()
 l:=newAuthLab(t);defer l.close()
 s:=l.s
 const n=4096
 keys:=make([]string,0,n)
 for i:=range n{
  k:=fmt.Sprintf("catalog/%05d",i)
  keys=append(keys,k)
  l.put(k,b5Text(uint64(88000+i),8<<10+(i%16)*2048))
  m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
 }
 for stage:=range 3 {
  if stage!=0 {
   var retire [][32]byte
   for i,k:=range keys{
    if l.want[k]==nil||stage==1&&i%5>=2||stage==2&&i%7==0 {continue}
    d,e:=decodeHexSHA256(l.man(k).ObjectSHA256);mustOK(t,e)
    retire=append(retire,d);mustOK(t,s.DeleteObject("b",k));delete(l.want,k)
   }
   zero:=0
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan));mustOK(t,s.authRetireMany(retire,true))
  }
  files,e:=s.authFiles();mustOK(t,e)
  _,hit:=s.agGroupedStatus(files)
  if hit!=(stage<2){t.Fatalf("group-route coverage mismatch: stage=%d active=%d hit=%v",stage,len(files),hit)}
  want,e:=ma1762StockStatus(s);mustOK(t,e)
  if want.Records!=len(l.want){t.Fatal("whole native report count mismatch")}
  for pair:=range 9{for step:=range 2{
   arm:=(pair+step)%2
   var a,b runtime.MemStats;var got AuthStatus
   runtime.ReadMemStats(&a);ts:=time.Now()
   if arm==0{got,e=ma1762StockStatus(s)}else{got,e=s.AuthorityStatus()}
   ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
   mustOK(t,e)
   if !reflect.DeepEqual(want,got){t.Fatal("whole native status differs")}
   t.Logf("MA1763 row stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d records=%d grouped=%v",stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,got.Records,hit)
  }}
 }
 l.close();l.open();l.exact("all retained native status fixtures")
}
