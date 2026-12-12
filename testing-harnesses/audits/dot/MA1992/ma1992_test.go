package main

import (
 "net/http"
 "net/http/httptest"
 "os"
 "path/filepath"
 "sync/atomic"
 "testing"
)

func TestMA1992RestoreBudgetAndCleanup(t *testing.T){
 r:=newDF22Remote(t)
 dir,want:=df38Setup(t,r,"group-budget",8,4<<20)
 var ranges atomic.Int64
 var denyAfter atomic.Int64
 proxy:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,q *http.Request){
  if q.Method==http.MethodGet&&q.Header.Get("Range")!=""{
   n:=ranges.Add(1)
   if d:=denyAfter.Load();d>0&&n>=d{
    http.Error(w,"ordinary fixture endpoint temporarily unavailable",http.StatusForbidden)
    return
   }
  }
  df38Forward(w,q,r.url)
 }))
 defer proxy.Close()
 df38Repoint(t,dir,proxy.URL)
 base:=t.TempDir(); art:=filepath.Join(base,"artifact")
 df38Backup(t,dir,art)
 before:=ranges.Load()
 t.Run("budget fallback",func(t *testing.T){
  old:=remoteScanHeld.Add(remoteScanBudget)
  defer remoteScanHeld.Add(-remoteScanBudget)
  dest:=filepath.Join(base,"budget-local")
  rep,e:=RemoteBackupRestore(RemoteRestoreOptions{Artifact:art,Dest:dest,Mode:"local"})
  if e!=nil||rep.RecalledPacks!=8{t.Fatalf("stock fallback under shared pressure %v %+v",e,rep)}
  if got:=remoteScanHeld.Load();got!=old{t.Fatalf("window reservation leaked: %d want %d",got,old)}
  if n:=ranges.Load()-before;n<=8{t.Fatalf("expected existing small read fallback, got %d GETs",n)}
  df38Read(t,dest,want)
 })
 t.Run("private directory cleanup on read failure",func(t *testing.T){
  before:=ranges.Load()
  denyAfter.Store(before+2)
  defer denyAfter.Store(0)
  dest:=filepath.Join(base,"unpublished")
  _,e:=RemoteBackupRestore(RemoteRestoreOptions{Artifact:art,Dest:dest,Mode:"local"})
  if e==nil||ranges.Load()<before+2{t.Fatal("expected signed fixture read failure",e)}
  if _,e=os.Stat(dest);!os.IsNotExist(e){t.Fatalf("unfinished restore became visible: %v",e)}
  if l,e:=filepath.Glob(dest+".restoring-*");e!=nil||len(l)!=0{t.Fatalf("unfinished directory not cleaned: %v %v",l,e)}
  if got:=remoteScanHeld.Load();got!=0{t.Fatalf("cleanup leaked scan windows: %d",got)}
 })
}
