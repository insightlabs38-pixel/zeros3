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

func ma2144CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

type ma2144Index struct {
 Win map[[32]byte]agLoc
 Groups map[uint64]int64
 Older map[[32]byte][]uint64
}

func ma2144Snapshot(s *Store) (ma2144Index,int,int) {
 x:=&s.auth.ag
 st:=ma2144Index{maps.Clone(x.win), map[uint64]int64{}, map[[32]byte][]uint64{}}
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

func TestMA2144CompactionHotAndMixedHoldout(t *testing.T) {
 defer ma2144Mode.Store(0)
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
 var indexBefore,indexAfter ma2144Index
 var wantRep AGReport
 for rep:=range 9 {
  for j:=range 4 {
   mode:=(rep+j)%4; ma2144Mode.Store(int32(mode))
   d,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"copy-"); mustOK(t,e)
   mustOK(t,os.CopyFS(d,os.DirFS(l.dir)))
   runtime.GC()
   var a,b,c,dd runtime.MemStats
   runtime.ReadMemStats(&a); start,cpu0:=time.Now(),ma2144CPU(t)
   s,e:=OpenStore(d); mustOK(t,e)
   mustOK(t,s.agRefresh())
   openWall,openCPU:=time.Since(start).Nanoseconds(),ma2144CPU(t)-cpu0
   runtime.ReadMemStats(&b)
   before,slots,capacity:=ma2144Snapshot(s)
   runtime.ReadMemStats(&c); start,cpu0=time.Now(),ma2144CPU(t)
   reports,e:=s.agCompact(false); mustOK(t,e)
   compactWall,compactCPU:=time.Since(start).Nanoseconds(),ma2144CPU(t)-cpu0
   runtime.ReadMemStats(&dd)
   after,_,_:=ma2144Snapshot(s)
   if rep==0&&mode==0 {
    indexBefore,indexAfter,wantRep=before,after,reports
    if reports.Compacted<2||reports.FramesCopied==0 {t.Fatal("need actual mixed compaction",reports)}
   }
   if !reflect.DeepEqual(before,indexBefore)||!reflect.DeepEqual(after,indexAfter)||reports!=wantRep {t.Fatal("membership/live bytes/offsets/reports changed",rep,mode,reports,wantRep)}
   s.Close()
   s,e=OpenStore(d); mustOK(t,e)
   for k,want:=range l.want {
    _,got,e:=s.GetObject("b",k); if e!=nil||!bytes.Equal(got,want) {t.Fatal("reopened content",k,e)}
   }
   for j,r:=range records {if _,ok:=after.Win[r.SHA]; j>=3&&!ok {t.Fatal("lost winner",j)} }
   s.Close();mustOK(t,os.RemoveAll(d))
   t.Logf("MA2144 row rep=%d mode=%d slots=%d capacity=%d open_alloc=%d open_cpu=%d open_wall=%d compact_alloc=%d compact_cpu=%d compact_wall=%d groups=%d copied=%d dropped=%d reclaimed=%d",rep,mode,slots,capacity,b.TotalAlloc-a.TotalAlloc,openCPU,openWall,dd.TotalAlloc-c.TotalAlloc,compactCPU,compactWall,reports.Compacted,reports.FramesCopied,reports.TombsDropped,reports.BytesReclaimed)
  }
 }
}
