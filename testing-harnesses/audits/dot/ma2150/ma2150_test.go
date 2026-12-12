//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "maps"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2150CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

type ma2150Index struct {
 Win map[[32]byte]agLoc
 Groups map[uint64]int64
 Older map[[32]byte][]uint64
}

func ma2150Snapshot(s *Store) (ma2150Index,int,int) {
 x:=&s.auth.ag
 st:=ma2150Index{maps.Clone(x.win), map[uint64]int64{}, map[[32]byte][]uint64{}}
 var slots,capacity int
 for seq,g:=range x.groups {st.Groups[seq]=g.live}
 for sha,xs:=range x.older {
  slots+=len(xs)
  capacity+=cap(xs)
  v:=slices.Clone(xs)
  slices.Sort(v)
  st.Older[sha]=slices.Compact(v)
 }
 return st,slots,capacity
}

func TestMA2150SealedReloadScratch(t *testing.T) {
 defer ma2150Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz")); if e!=nil||len(paths)<3 {t.Fatal("official zstd corpus",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data { if len(v)>=32<<10 {names=append(names,k)} }; slices.Sort(names)
 if len(names)<16 {t.Fatal("need at least 16 public files")}
 b9Grouped(t,256<<10)
 l:=newAuthLab(t)
 var records []*authRecord
 for i,k:=range names[:16] {
   body:=data[k][:32<<10]
   l.put(fmt.Sprintf("object-%02d",i),body)
   rec:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin}
   for j:=0;j<len(body);j+=1024 {v:=body[j:j+1024]; h,e:=l.s.casWrite(v);mustOK(t,e);rec.Pieces=append(rec.Pieces,authPiece{h,int64(len(v))})}
   records=append(records,rec)
 }
 // Keep a few winners in old groups, retire a few with existing raw bodies,
 // and overwrite the hot subset across multiple group boundaries.
 for n:=0;n<245;n++ {
  for j,r:=range records {
   if n>0 {
       switch {
       case j<6:
       case j<10 && (n%3==j%3 || n<230): continue
       case j>=10 && n%13!=j%13: continue
       }
   }
   r.Gen++; mustOK(t,l.s.authPublish(r))
  }
 }
 for _,r:=range records[:3] {mustOK(t,l.s.authRetire(r.SHA))}
 l.close()
 var reference ma2150Index
 for rep:=range 7 {
  for j:=range 4 {
   mode:=(rep+j)%4; ma2150Mode.Store(int32(mode))
   runtime.GC()
   var a,b runtime.MemStats
   runtime.ReadMemStats(&a)
   start,cpu0:=time.Now(),ma2150CPU(t)
   var groups int
   for range 12 {
    l.open()
    mustOK(t,l.s.agRefresh())
    index,_,_:=ma2150Snapshot(l.s)
    groups=len(l.s.auth.ag.groups)
    if groups<7 {t.Fatal("sealed reload shape",groups)}
    if reference.Win==nil {reference=index}
    if !reflect.DeepEqual(index,reference) {t.Fatal("exact reload state",rep,mode)}
    l.close()
   }
   wall,cpu:=time.Since(start).Nanoseconds(),ma2150CPU(t)-cpu0
   runtime.ReadMemStats(&b)
   t.Logf("MA2150 row rep=%d mode=%d groups=%d opens=12 alloc=%d cpu=%d wall=%d",rep,mode,groups,b.TotalAlloc-a.TotalAlloc,cpu,wall)
  }
 }
 l.open()
 for k,want:=range l.want {
   _,got,e:=l.s.GetObject("b",k)
   if e!=nil||!bytes.Equal(got,want) {t.Fatal("exact original object",k,e)}
 }
}
