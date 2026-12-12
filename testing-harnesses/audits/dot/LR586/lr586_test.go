package main

import (
 "cmp"
 "fmt"
 "runtime"
 "slices"
 "testing"
 "time"
)

func TestLR586GroupedAuthorityMetadataReads(t *testing.T) {
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 agWanted,agTargetBytes=true,16<<10
 defer func(){agWanted,agTargetBytes=old,oldT}()
 l:=newAuthLab(t);defer l.close()
 s:=l.s
 names:=make([]string,0,768)
 for i:=range 768{
  name:=fmt.Sprintf("item/%04d",i)
  names=append(names,name);l.put(name,b5Text(uint64(9000+i),16<<10+(i%4)*1024))
  m:=l.man(name);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
  mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:name}))
 }
 type row struct{sha [32]byte; loc agLoc; ordinal int}
 type info struct{form byte; depth int; size int64; sha [32]byte}
 for stage:=range 2{
  if stage==1{
   var expire [][32]byte
   for i,k:=range names{
    if i%4==0||i>=256&&i<512{
     m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
     expire=append(expire,d)
     mustOK(t,s.DeleteObject("b",k));delete(l.want,k)
    }
   }
   zero:=0
   plan,e:=s.PlanHistoryPrune(historyPruneOptions{Bucket:"b",KeepLast:&zero});mustOK(t,e)
   mustOK(t,s.ApplyHistoryPrune(&plan));mustOK(t,s.authRetireMany(expire,true))
  }
  files,e:=s.authFiles();mustOK(t,e)
  x:=&s.auth.ag
  x.mu.RLock()
  rows:=make([]row,0,len(files))
  for i,d:=range files {
   loc,ok:=x.win[d]
   if !ok||loc.kind!=agRecordFrame{x.mu.RUnlock();t.Fatal("native grouped frame missing")}
   rows=append(rows,row{d,loc,i})
  }
  groupCount:=len(x.groups);x.mu.RUnlock()
  if groupCount<4||len(rows)<300{t.Fatal("fixture did not exercise enough native grouped data")}
  status,e:=s.AuthorityStatus();mustOK(t,e)
  if status.Records!=len(rows){t.Fatal("native status count differs")}
  readInfo:=func(p []byte,r row)info{
   a,e:=unmarshalAuthRecord(p);mustOK(t,e)
   if a.SHA!=r.sha{t.Fatal("known-byte authority identity differs")}
   return info{a.Form,int(a.Depth),a.Size,a.SHA}
  }
  oldRows:=make([]info,len(rows))
  for _,r:=range rows{p,e:=s.agReadRecord(r.sha,r.loc);mustOK(t,e);oldRows[r.ordinal]=readInfo(p,r)}
  for pair:=range 7{for step:=range 4{
   arm:=(pair+step)%4
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a);ts:=time.Now()
   ordered:=rows
   if arm!=0{
    ordered=slices.Clone(rows)
    slices.SortFunc(ordered,func(a,b row)int{return cmp.Or(cmp.Compare(a.loc.seq,b.loc.seq),cmp.Compare(a.loc.off,b.loc.off))})
   }
   got:=make([]info,len(rows))
   var bytesRead,calls int64
   if arm<=1{
    for _,r:=range ordered{
     p,e:=s.agReadRecord(r.sha,r.loc);mustOK(t,e)
     bytesRead+=r.loc.n;calls++;got[r.ordinal]=readInfo(p,r)
    }
   }else{
    const capWindow int64=64<<10
    var gap int64=256
    if arm==3{gap=4096}
    buf:=make([]byte,capWindow)
    for i:=0;i<len(ordered);{
     first:=ordered[i]
     start,end:=first.loc.off,first.loc.off+first.loc.n
     if end-start>capWindow{t.Fatal("fixture exceeded bounded frame window")}
     j:=i+1
     for j<len(ordered){
      n:=ordered[j].loc
      if n.seq!=first.loc.seq||n.off<end||n.off-end>gap||n.off+n.n-start>capWindow{break}
      end=n.off+n.n;j++
     }
     window:=buf[:end-start]
     x.mu.RLock()
     g:=x.groups[first.loc.seq]
     if g==nil{x.mu.RUnlock();t.Fatal("stable test group disappeared")}
     k,e:=g.f.ReadAt(window,start);x.mu.RUnlock();mustOK(t,e)
     calls++;bytesRead+=int64(k)
     for _,r:=range ordered[i:j]{
      startAt:=r.loc.off-start
      kind,p,n,ok:=agParse(window[startAt:startAt+r.loc.n])
      if !ok||kind!=agRecordFrame||n!=r.loc.n||agFrameSHA(kind,p)!=r.sha{t.Fatal("unchanged native frame checks failed")}
      got[r.ordinal]=readInfo(p,r)
     }
     i=j
    }
   }
   ns:=time.Since(ts).Nanoseconds();runtime.ReadMemStats(&b)
   if !slices.Equal(oldRows,got){t.Fatal("native grouped metadata answers differ")}
   t.Logf("LR586 row stage=%d pair=%d arm=%d ns=%d alloc=%d allocations=%d bytes=%d calls=%d exact=%d groups=%d",stage,pair,arm,ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,bytesRead,calls,len(got),groupCount)
  }}
 }
 l.exact("native objects after metadata study")
}
