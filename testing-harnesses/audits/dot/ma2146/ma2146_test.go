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

func ma2146CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

type ma2146Index struct {
 Win map[[32]byte]agLoc
 Groups map[uint64]int64
 Older map[[32]byte][]uint64
}

func ma2146Snapshot(s *Store) (ma2146Index,int,int) {
 x:=&s.auth.ag
 st:=ma2146Index{maps.Clone(x.win), map[uint64]int64{}, map[[32]byte][]uint64{}}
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

func TestMA2146OrdinaryFloorCompactionHoldout(t *testing.T) {
 for _,dense:=range []bool{false,true} {
  t.Run(fmt.Sprint(dense),func(t *testing.T){ma2146Case(t,dense)})
 }
}
func ma2146Case(t *testing.T,dense bool) {
 defer ma2146Mode.Store(0)
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"nginx-*.tar.gz")); if e!=nil||len(paths)<3 {t.Fatal("official release corpus",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data { if len(v)>=8192 {names=append(names,k)} }; slices.Sort(names)
 b9Grouped(t,1<<20)
 l:=newAuthLab(t)
 var records []*authRecord
 seen:=map[[32]byte]bool{}
 for _,k:=range names {
   for j:=0;j+32<=len(data[k])&&j<8192&&len(records)<112;j+=161 {
    word:=data[k][j:j+32]
    body:=bytes.Repeat(word,1024)
    sha:=sha256.Sum256(body)
    if seen[sha] {continue}
    seen[sha]=true
    l.put(fmt.Sprintf("object-%03d",len(records)),body)
    rec:=&authRecord{SHA:sha,Size:int64(len(body)),Form:authFormPin,Gen:1,Pieces:make([]authPiece,1024)}
    h,e:=l.s.casWrite(word);mustOK(t,e)
    for i:=range rec.Pieces {rec.Pieces[i]=authPiece{h,int64(len(word))}}
    mustOK(t,l.s.authPublish(rec))
    records=append(records,rec)
   }
 }
 if len(records)!=112 {t.Fatal("fixture keys",len(records))}
 for n:=0;n<6;n++ {
  if dense&&n>0 {break}
  for j,r:=range records {
   if (dense&&j%3!=0)||(!dense&&j%2!=0) {continue}
   r.Gen++; mustOK(t,l.s.authPublish(r))
  }
 }
 l.close()
 var indexBefore,indexAfter ma2146Index
 var wantRep AGReport
 for rep:=range 7 {
  for j:=range 4 {
   mode:=(rep+j)%4; ma2146Mode.Store(int32(mode))
   d,e:=os.MkdirTemp(os.Getenv("TMPDIR"),"copy-"); mustOK(t,e)
   mustOK(t,os.CopyFS(d,os.DirFS(l.dir)))
   runtime.GC()
   var a,b,c,dd runtime.MemStats
   runtime.ReadMemStats(&a); start,cpu0:=time.Now(),ma2146CPU(t)
   s,e:=OpenStore(d); mustOK(t,e)
   mustOK(t,s.agRefresh())
   openWall,openCPU:=time.Since(start).Nanoseconds(),ma2146CPU(t)-cpu0
   runtime.ReadMemStats(&b)
   before,slots,capacity:=ma2146Snapshot(s)
   runtime.ReadMemStats(&c); start,cpu0=time.Now(),ma2146CPU(t)
   reports,e:=s.agCompact(false); mustOK(t,e)
   compactWall,compactCPU:=time.Since(start).Nanoseconds(),ma2146CPU(t)-cpu0
   runtime.ReadMemStats(&dd)
   after,_,_:=ma2146Snapshot(s)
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
   for j,r:=range records {if _,ok:=after.Win[r.SHA]; !ok {t.Fatal("lost winner",j)} }
   s.Close();mustOK(t,os.RemoveAll(d))
   t.Logf("MA2146 row dense=%t rep=%d mode=%d slots=%d capacity=%d open_alloc=%d open_cpu=%d open_wall=%d compact_alloc=%d compact_cpu=%d compact_wall=%d groups=%d copied=%d dropped=%d reclaimed=%d retained_frame_backing=%d scratch=%d",dense,rep,mode,slots,capacity,b.TotalAlloc-a.TotalAlloc,openCPU,openWall,dd.TotalAlloc-c.TotalAlloc,compactCPU,compactWall,reports.Compacted,reports.FramesCopied,reports.TombsDropped,reports.BytesReclaimed,ma2146Retained.Load(),ma2146Scratch.Load())
  }
 }
}
