//go:build linux

package main

import(
 "fmt"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

func TestMA1764GroupedStatusReleasesPinnedHandles(t *testing.T){
 g1CDCSpecific(t,"cdcbaseline")
 old,oldT:=agWanted,agTargetBytes
 defer func(){agWanted,agTargetBytes=old,oldT}()
 for _,over:=range []bool{false,true}{
  t.Run(fmt.Sprint(over),func(t *testing.T){
   agWanted,agTargetBytes=true,8<<10
   if over{agTargetBytes=512}
   l:=newAuthLab(t);defer l.close()
   const n=640
   s:=l.s
   for i:=range n{
    k:=fmt.Sprintf("handles/%04d",i);l.put(k,b5Text(uint64(119000+i),16<<10+(i%5)*1024))
    m:=l.man(k);d,e:=decodeHexSHA256(m.ObjectSHA256);mustOK(t,e)
    mustOK(t,s.authEnsurePin(&authObj{sha:d,man:m,bucket:"b",key:k}))
   }
   files,e:=s.authFiles();mustOK(t,e)
   _,useGrouped:=s.agGroupedStatus(files)
   if useGrouped==over{t.Fatal("expected normal and over-limit lanes")}
   prefix:=filepath.Clean(s.agDir())+string(os.PathSeparator)
   handles:=func()int{
    list,e:=os.ReadDir("/proc/self/fd");mustOK(t,e)
    open:=0
    for _,ent:=range list{
     dst,e:=os.Readlink(filepath.Join("/proc/self/fd",ent.Name()))
     if e==nil&&strings.HasPrefix(dst,prefix){open++}
    }
    return open
   }
   before:=handles()
   if before<1||over&&before<=32{t.Fatal("native handle fixture unexpectedly small")}
   done:=make(chan error,8)
   for range 8{
    go func(){
     for range 20{
      status,e:=s.AuthorityStatus()
      if e!=nil{done<-e;return}
      if status.Records!=n||status.ByForm["pin"]!=n{
       done<-fmt.Errorf("normal status changed during concurrent readers");return
      }
     }
     done<-nil
    }()
   }
   var last error
   for range 8{if e:=<-done;e!=nil{last=e}}
   mustOK(t,last)
   after:=handles()
   if after!=before{t.Fatalf("pinned group handles remained: before %d after %d",before,after)}
   t.Logf("MA1764 row over=%v before=%d after=%d reports=160 grouped=%v",over,before,after,useGrouped)
  })
 }
}
