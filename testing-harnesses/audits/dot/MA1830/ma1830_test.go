//go:build linux

package main

import(
 "context"
 "crypto/sha256"
 "encoding/binary"
 "errors"
 "os"
 "slices"
 "sync/atomic"
 "testing"
 "time"
)

func TestMA1830BorrowedWindowsFinishAndAbort(t *testing.T){
 s,e:=OpenStore(t.TempDir());mustOK(t,e)
 defer s.Close()
 const n=192
 b,e:=s.newPackBuilder(tierHot,nil,n);mustOK(t,e)
 rows:=make([]compactCandidate,0,n)
 ord:=make(map[[32]byte]int,n)
 for i:=range n{
  p:=make([]byte,64<<10)
  binary.LittleEndian.PutUint64(p[:8],uint64(i))
  // Distinct valid payloads with repeated byte patterns around window ends.
  for j:=8;j<len(p);j++{p[j]=byte(j*17+i*41)}
  sum:=sha256.Sum256(p)
  b.Add(sum,p);rows=append(rows,compactCandidate{sum:sum,size:int64(len(p))});ord[sum]=i
 }
 path,entries,e:=b.Finish();mustOK(t,e)
 _,e=s.publishPack(tierHot,path,entries);mustOK(t,e)
 cache:=&packFDCache{max:16,m:make(map[string]*packFD)}
 cache.lru.next,cache.lru.prev=&cache.lru,&cache.lru
 defer cache.close()
 r:=func(sum [32]byte)([]byte,error){h:=packHandles{fds:cache};defer h.close();return s.casReadH(sum,nil,&h)}
 var inflight,second atomic.Int64
 delayed:=false
 borrow:=func(sum [32]byte,buf []byte)([]byte,error){
  inflight.Add(1)
  defer inflight.Add(-1)
  if delayed&&ord[sum]>=stageWindowRecords{second.Add(1);time.Sleep(time.Millisecond)}
  h:=packHandles{fds:cache,verifyScratch:&buf};defer h.close()
  return s.casReadH(sum,nil,&h)
 }
 fail:=func(_ compactCandidate,e error)error{return e}
 var ah,bh [32]byte
 a,ae,e:=s.stagePackWithin(tierHot,rows,r,fail,nil,-1,nil,&ah);mustOK(t,e)
 defer os.Remove(a)
 z,ze,e:=s.stagePackWithin(tierHot,rows,r,fail,nil,-1,nil,&bh,borrow);mustOK(t,e)
 defer os.Remove(z)
 if ah!=bh||!slices.Equal(ae,ze)||inflight.Load()!=0{t.Fatal("stage bytes, order, or lifetime differ")}
 _,e=verifyPackExact(z,ze,bh);mustOK(t,e)
 first,e:=os.ReadDir(tierTmpDir(s.root,tierHot));mustOK(t,e)
 delayed=true
 p,es,e:=s.stagePackWithin(tierHot,rows,r,fail,nil,640<<10,nil,nil,borrow)
 if p!=""||len(es)!=0||!errors.Is(e,errMaintStageBudget)||inflight.Load()!=0||second.Load()==0{
  t.Fatal("budget abort did not join the started pending window",p,len(es),e,inflight.Load(),second.Load())
 }
 p,es,e=s.stagePackWithin(tierHot,rows,r,fail,nil,-1,func()error{return context.Canceled},nil,borrow)
 if p!=""||len(es)!=0||!errors.Is(e,context.Canceled)||inflight.Load()!=0{
  t.Fatal("normal cancellation did not unwind",p,len(es),e,inflight.Load())
 }
 last,e:=os.ReadDir(tierTmpDir(s.root,tierHot));mustOK(t,e)
 if len(first)!=len(last){t.Fatal("aborted staging left an extra temporary file")}
 t.Logf("MA1830 row records=%d pending_second=%d exact=true",n,second.Load())
}
