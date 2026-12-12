//go:build linux
package main

import (
 "bytes"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

func lr680Reframe(t *testing.T, dir string, block int64) {
 t.Helper()
 s,e:=OpenStore(dir)
 if e!=nil{t.Fatal(e)}
 d:=s.journal.log.st.Load().desc
 prior:=*d
 hs,e:=newSealHasher(&sealDesc{Store:d.Store,HashBlock:d.HashBlock})
 if e!=nil{s.Close();t.Fatal(e)}
 j:=filepath.Join(dir,"journal")
 h:=filepath.Join(j,journalHistoryDir)
 lr680BlockSize.Store(block)
 m,e:=s.writeSealSegment(h,d.Store,0,0,d.End,d.End,hs)
 lr680BlockSize.Store(0)
 if e!=nil{s.Close();t.Fatal(e)}
 hashes,tail,e:=hs.finish()
 if e!=nil||!slices.Equal(hashes,d.Blocks)||!bytes.Equal(tail,d.Tail){s.Close();t.Fatal("checkpoint proof changed",e)}
 if e=s.Close();e!=nil{t.Fatal(e)}
 next:=prior
 next.Generation++
 next.Segs=[]sealSegMeta{m}
 if e=writeFileDurable(filepath.Join(dir,"tmp"),filepath.Join(j,journalSealDesc),next.encode());e!=nil{t.Fatal(e)}
 st,e:=loadSealState(j,"")
 if e!=nil||st==nil||len(st.segs)!=1{t.Fatal("reframed segment verifies with stock",e)}
 for _,old:=range prior.Segs {
   if e=os.Remove(filepath.Join(h,old.name()));e!=nil{t.Fatal(e)}
 }
 if e=syncDir(h);e!=nil{t.Fatal(e)}
}

func TestLR680ReframeSmallSeals(t *testing.T){
 splitJournalWriter(t)
 defer lr680BlockSize.Store(0)
 l:=newAuthLab(t)
 payload:=bytes.Repeat([]byte("exact verification stable payload\n"),147)
 var checkpoints []journalCursor
 for w:=0;w<24;w++{
  for i:=0;i<32;i++{l.put(fmt.Sprintf("key-%04d-%04d",w,i),payload)}
  if e:=l.s.nsConsolidate(true);e!=nil{t.Fatal(e)}
  if rep:=df40Seal(t,l.s);rep.NewSegments!=1{t.Fatal("native explicit seal",rep)}
  if w==5||w==11||w==17||w==22{
   c,e:=readJournalCursorJ1(l.s,nil)
   if e!=nil{t.Fatal(e)}
   checkpoints=append(checkpoints,c)
  }
 }
 id:=l.s.formatSnapshot().StoreID
 l.close()
 base,e:=OpenStoreShared(l.dir)
 if e!=nil{t.Fatal(e)}
 defer base.Close()
 logical:=df40Raw(t,base)
 x,y,n:=lr678HistorySpace(t,l.dir)
 t.Logf("LR680 space class=stock bytes=%d physical=%d segments=%d",x,y,n)
 for _,opt:=range []struct{name string; block int64}{{"copy",0},{"4k",4<<10},{"16k",16<<10},{"64k",64<<10},{"256k",256<<10}}{
  t.Run(opt.name,func(t *testing.T){
    dir:=t.TempDir()
    if e:=os.CopyFS(dir,os.DirFS(l.dir));e!=nil{t.Fatal(e)}
    if opt.block==0 {lr678Merge(t,dir,id)}else{lr680Reframe(t,dir,opt.block)}
    rebuilt,e:=OpenStoreShared(dir)
    if e!=nil{t.Fatal(e)}
    defer rebuilt.Close()
    if got:=df40Raw(t,rebuilt);!bytes.Equal(got,logical){t.Fatal("reframing changed logical journal bytes")}
    results,e:=rebuilt.Verify(true)
    if e!=nil||!results.OK(){t.Fatal("deep validity",results,e)}
    if _,got,e:=rebuilt.GetObject("b","key-0023-0031");e!=nil||!bytes.Equal(got,payload){t.Fatal("exact object on normal read",e)}
    x,y,n:=lr678HistorySpace(t,dir)
    t.Logf("LR680 space class=%s bytes=%d physical=%d segments=%d",opt.name,x,y,n)
    for ai,prev:=range checkpoints{
     want,e:=readJournalCursorJ1(base,&prev)
     if e!=nil{t.Fatal(e)}
     for trial:=0;trial<5;trial++{
      for arm:=0;arm<2;arm++{
       mode:=(trial+arm)%2
       s:=[]*Store{base,rebuilt}[mode]
       runtime.GC()
       var a,b runtime.MemStats
       runtime.ReadMemStats(&a)
       now:=time.Now()
       for range 7{
        got,e:=readJournalCursorJ1(s,&prev)
        if e!=nil||got!=want{t.Fatal("exact prior cursor",got,e)}
       }
       ns:=time.Since(now).Nanoseconds()
       runtime.ReadMemStats(&b)
       t.Logf("LR680 row class=%s anchor=%d rep=%d arm=%d alloc=%d wall=%d",opt.name,ai,trial,mode,b.TotalAlloc-a.TotalAlloc,ns)
      }
     }
    }
  })
 }
}
