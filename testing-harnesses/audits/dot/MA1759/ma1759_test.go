package main

import (
 "cmp"
 "fmt"
 "math/bits"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

// Test-only status adapter for stores quiescent during the entire report. Same
// incumbent legacy fallback and checks, but one guarded window per group run.
func ma1759AuthorityStatus(s *Store, maxGap int64) (AuthStatus,int64,int64,error) {
 st:=AuthStatus{ByForm:map[string]int{},AdmissionTiers:make(map[string]authorityAdmissionTier,len(authTierLimits))}
 for name,limit:=range authTierLimits{st.AdmissionTiers[name]=authorityAdmissionTier{limit.Replay,limit.Amp,limit.Depth,limit.Mem,limit.Hard}}
 s.formatMu.Lock();st.FormatVersion=s.format.StoreFormatVersion;s.formatMu.Unlock()
 files,e:=s.authFiles()
 if e!=nil{return st,0,0,e}
 type row struct{loc agLoc;index int32}
 var calls,readBytes int64
 add:=func(r *authRecord,n int64){
  st.RecordBytes+=n;st.Records++
  st.ByForm[[...]string{"","pin","rep","delta"}[r.Form]]++
  st.MaxDepth=max(st.MaxDepth,int(r.Depth))
 }
 x:=&s.auth.ag
 x.mu.RLock()
 var grouped int
 for _,d:=range files {
  if loc,ok:=x.win[d];ok&&loc.kind==agRecordFrame{grouped++}
 }
 x.mu.RUnlock()
 if grouped<96 {
  for _,d:=range files{
   rec,e:=s.authLoad(d)
   if e!=nil{return st,calls,readBytes,e}
   if rec==nil{return st,calls,readBytes,fmt.Errorf("stable fixture record unavailable")}
   add(rec,s.authRecordBytes(d))
  }
  return st,calls,readBytes,nil
 }
 byFile:=make([]row,0,grouped)
 legacy:=make([]int32,0,len(files)-grouped)
 x.mu.RLock()
 for i,d:=range files {
  if loc,ok:=x.win[d];ok&&loc.kind==agRecordFrame{
   byFile=append(byFile,row{loc,int32(i)})
  }else{legacy=append(legacy,int32(i))}
 }
 x.mu.RUnlock()
 for _,i:=range legacy {
  d:=files[i]
  rec,e:=s.authLoad(d)
  if e!=nil{return st,calls,readBytes,e}
  if rec==nil{return st,calls,readBytes,fmt.Errorf("stable fixture record unavailable")}
  add(rec,s.authRecordBytes(d))
 }
 slices.SortFunc(byFile,func(a,b row)int{return cmp.Or(cmp.Compare(a.loc.seq,b.loc.seq),cmp.Compare(a.loc.off,b.loc.off))})
 const limit=64<<10
 var buf []byte
 for i:=0;i<len(byFile);{
  first:=byFile[i].loc
  if first.n>limit{
   rec,e:=s.authLoad(files[byFile[i].index])
   if e!=nil{return st,calls,readBytes,e}
   if rec==nil{return st,calls,readBytes,fmt.Errorf("stable fixture record unavailable")}
   add(rec,first.n);i++;continue
  }
  start,end,sum:=first.off,first.off+first.n,first.n
  j:=i+1
  for j<len(byFile){
   n:=byFile[j].loc
   if n.seq!=first.seq||n.off<end||n.off-end>maxGap||n.off+n.n-start>limit||
      8*(n.off+n.n-start)>9*(sum+n.n){break}
   end=n.off+n.n;sum+=n.n;j++
  }
  if int64(cap(buf))<end-start{buf=make([]byte,max(4096,1<<bits.Len(uint(end-start-1))))}
  payload:=buf[:end-start]
  x.mu.RLock()
  g:=x.groups[first.seq]
  if g==nil{x.mu.RUnlock();return st,calls,readBytes,fmt.Errorf("stable fixture group unavailable")}
  got,e:=g.f.ReadAt(payload,start)
  x.mu.RUnlock()
  if e!=nil{return st,calls,readBytes,e}
  calls++;readBytes+=int64(got)
  for _,r:=range byFile[i:j]{
   off:=r.loc.off-start
   kind,p,n,ok:=agParse(payload[off:off+r.loc.n])
   d:=files[r.index]
   if !ok||kind!=agRecordFrame||n!=r.loc.n||agFrameSHA(kind,p)!=d{
    return st,calls,readBytes,fmt.Errorf("native frame validation failed")
   }
   rec,e:=unmarshalAuthRecord(p)
   if e!=nil{return st,calls,readBytes,e}
   if rec.SHA!=d{return st,calls,readBytes,fmt.Errorf("native record identity differs")}
   add(rec,r.loc.n)
  }
  i=j
 }
 return st,calls,readBytes,nil
}

func TestMA1759WholeAuthorityStatusWithGroupedReads(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes=old,oldT}()
 for _,holdout:=range []bool{false,true}{
  t.Run(fmt.Sprint(holdout),func(t *testing.T){
   agWanted,agTargetBytes=!holdout,32<<10
   l:=newAuthLab(t);defer l.close()
   s:=l.s
   names:=make([]string,0,768)
   for i:=range 768{
    if holdout&&i==256{agWanted=true}
    k:=fmt.Sprintf("status/%04d",i)
    names=append(names,k)
    l.put(k,b5Text(uint64(1900+i),16<<10+(i%7)*1024))
    m:=l.man(k)
    d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
   }
   for stage:=range 3{
    if stage!=0{
     var retire [][32]byte
     for i,k:=range names{
      if stage==1&&(i%4==0||i>=256&&i<512)||stage==2&&l.want[k]!=nil&&i%5!=0{
       m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
       retire=append(retire,d);mustOK(t,s.DeleteObject("b",k));delete(l.want,k)
      }
     }
     zero:=0
     p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
     mustOK(t,s.ApplyHistoryPrune(&p));mustOK(t,s.authRetireMany(retire,true))
    }
    want,e:=s.AuthorityStatus();mustOK(t,e)
    if want.Records!=len(l.want){t.Fatal("native reference count does not match fixture")}
    for pair:=range 7{for step:=range 3{
     arm:=(pair+step)%3
     var a,b runtime.MemStats
     var got AuthStatus
     var reads,n int64
     runtime.ReadMemStats(&a);ts:=time.Now()
     if arm==0{got,e=s.AuthorityStatus()}else{got,reads,n,e=ma1759AuthorityStatus(s,(int64(arm)-1)*256)}
     ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
     mustOK(t,e)
     if !reflect.DeepEqual(got,want){t.Fatal("whole native status differs")}
     t.Logf("MA1759 row mixed=%v stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d grouped_calls=%d grouped_bytes=%d records=%d",holdout,stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,reads,n,got.Records)
    }}
   }
   l.exact("after native metadata read status measurement")
  })
 }
}
