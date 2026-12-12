//go:build linux

package main

import(
 "cmp"
 "fmt"
 "math/bits"
 "os"
 "reflect"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

// This experiment accepts only a complete grouped inventory. Otherwise a normal
// status call is used. A bounded number of descriptors are pinned only until
// this one report returns; no status metadata live beyond the report.
func ma1761PinnedStatus(s *Store,capGroups int,after func()) (AuthStatus,bool,int,error) {
 fallback:=func()(AuthStatus,bool,int,error){a,e:=s.AuthorityStatus();return a,false,0,e}
 files,e:=s.authFiles()
 if e!=nil||len(files)<96||len(files)>8192{return fallback()}
 type row struct{loc agLoc;ordinal int32}
 rows:=make([]row,0,len(files))
 refs:=make(map[uint64]*os.File)
 defer func(){for _,f:=range refs{f.Close()}}()
 x:=&s.auth.ag
 ok:=func()bool{
  x.mu.RLock()
  defer x.mu.RUnlock()
  if !x.loaded||x.appending{return false}
  n:=0
  for _,loc:=range x.win{if loc.kind==agRecordFrame{n++}}
  if n!=len(files){return false}
  for i,d:=range files {
   loc,found:=x.win[d]
   if !found||loc.kind!=agRecordFrame||loc.n<=0||loc.n>64<<10{return false}
   rows=append(rows,row{loc,int32(i)})
   if refs[loc.seq]!=nil{continue}
   if len(refs)>=capGroups{return false}
   g:=x.groups[loc.seq]
   if g==nil{return false}
   syscall.ForkLock.RLock()
   fd,e:=syscall.Dup(int(g.f.Fd()))
   if e==nil{syscall.CloseOnExec(fd)}
   syscall.ForkLock.RUnlock()
   if e!=nil{return false}
   refs[loc.seq]=os.NewFile(uintptr(fd),"bounded grouped status view")
  }
  return true
 }()
 if !ok{return fallback()}
 st:=AuthStatus{ByForm:map[string]int{},AdmissionTiers:make(map[string]authorityAdmissionTier,len(authTierLimits))}
 for name,limit:=range authTierLimits{st.AdmissionTiers[name]=authorityAdmissionTier{limit.Replay,limit.Amp,limit.Depth,limit.Mem,limit.Hard}}
 s.formatMu.Lock();st.FormatVersion=s.format.StoreFormatVersion;s.formatMu.Unlock()
 if after!=nil{after()}
 slices.SortFunc(rows,func(a,b row)int{return cmp.Or(cmp.Compare(a.loc.seq,b.loc.seq),cmp.Compare(a.loc.off,b.loc.off))})
 var buf []byte
 for i:=0;i<len(rows);{
  first:=rows[i].loc
  start,end:=first.off,first.off+first.n
  j:=i+1
  for j<len(rows){
   n:=rows[j].loc
   if n.seq!=first.seq||n.off!=end||n.off+n.n-start>64<<10{break}
   end=n.off+n.n;j++
  }
  if int64(cap(buf))<end-start{buf=make([]byte,max(4096,1<<bits.Len(uint(end-start-1))))}
  p:=buf[:end-start]
  if _,e:=refs[first.seq].ReadAt(p,start);e!=nil{return fallback()}
  for _,r:=range rows[i:j] {
   off:=r.loc.off-start
   kind,d,n,ok:=agParse(p[off:off+r.loc.n])
   want:=files[r.ordinal]
   if !ok||kind!=agRecordFrame||n!=r.loc.n||agFrameSHA(kind,d)!=want{return fallback()}
   rec,e:=unmarshalAuthRecord(d)
   if e!=nil||rec.SHA!=want{return fallback()}
   st.RecordBytes+=n;st.Records++
   st.ByForm[[...]string{"","pin","rep","delta"}[rec.Form]]++
   st.MaxDepth=max(st.MaxDepth,int(rec.Depth))
  }
  i=j
 }
 return st,true,len(refs),nil
}

func TestMA1761BoundedPinnedAuthorityStatus(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes=old,oldT}()
 for _,mixed:=range []bool{false,true}{
  t.Run(fmt.Sprint(mixed),func(t *testing.T){
   agWanted,agTargetBytes=!mixed,8<<10
   l:=newAuthLab(t);defer l.close()
   s:=l.s
   keys:=make([]string,0,768)
   add:=func(i int){
    k:=fmt.Sprintf("report/%04d",i)
    keys=append(keys,k);l.put(k,b5Text(uint64(46000+i),16<<10+(i%5)*1024))
    d,e:=decodeHexSHA256(l.man(k).ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:l.man(k),bucket:"b",key:k}))
   }
   for i:=range 640{
    if mixed&&i==192{agWanted=true}
    add(i)
   }
   want,e:=s.AuthorityStatus();mustOK(t,e)
   for pair:=range 7{for step:=range 2{
    arm:=(pair+step)%2
    var a,b runtime.MemStats;var got AuthStatus
    var hit bool;var pinned int
    runtime.ReadMemStats(&a);at:=time.Now()
    if arm==0{got,e=s.AuthorityStatus()}else{got,hit,pinned,e=ma1761PinnedStatus(s,32,nil)}
    ns:=time.Since(at).Nanoseconds();runtime.ReadMemStats(&b)
    mustOK(t,e)
    if !reflect.DeepEqual(got,want)||arm==1&&hit==mixed{t.Fatal("full status or intentional fallback differs")}
    t.Logf("MA1761 row mixed=%v pair=%d arm=%d ns=%d alloc=%d allocations=%d pinned=%d",mixed,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,pinned)
   }}
   got,hit,_,e:=ma1761PinnedStatus(s,1,nil);mustOK(t,e)
   if hit||!reflect.DeepEqual(want,got){t.Fatal("low fd budget failed old status fallback")}
   if mixed{return}
   var reclaimed int64
   got,hit,_,e=ma1761PinnedStatus(s,32,func(){
    for i:=640;i<704;i++{add(i)}
    shas:=make([][32]byte,0,400)
    for _,k:=range keys[:400]{
     d,e:=decodeHexSHA256(l.man(k).ObjectSHA256);mustOK(t,e)
     shas=append(shas,d)
     mustOK(t,s.DeleteObject("b",k));delete(l.want,k)
    }
    zero:=0
    p,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
    mustOK(t,s.ApplyHistoryPrune(&p));mustOK(t,s.authRetireMany(shas,true))
    r,e:=s.agCompact(false);mustOK(t,e);reclaimed=r.BytesReclaimed
   });mustOK(t,e)
   if !hit||reclaimed==0||!reflect.DeepEqual(want,got){t.Fatal("pinned status did not retain exact old group snapshot across valid writes")}
   fresh,e:=s.AuthorityStatus();mustOK(t,e)
   if fresh.Records!=len(l.want)||fresh.Records==want.Records{t.Fatal("fresh reader did not observe current state")}
   l.exact("current bodies after pinned status")
  })
 }
}
