//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)

func ma2154CPU(t *testing.T) int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}
func TestMA2154SealWriterSingleBacking(t *testing.T) {
 paths,e:=filepath.Glob(filepath.Join(os.Getenv("LR631_CORPUS"),"zstd-*.tar.gz"))
 if e!=nil||len(paths)<3 {t.Fatal("pinned zstd release corpus",e)}
 data:=lr651Tar(t,paths[len(paths)-1])
 var names []string
 for k,v:=range data {if len(v)>=32<<10 {names=append(names,k)}};slices.Sort(names)
 l:=newAuthLab(t)
 mustOK(t,l.s.ensureFeature(agFeature))
 body:=data[names[0]][:32<<10]
 l.put("target",body)
 rec:=&authRecord{SHA:sha256.Sum256(body),Size:int64(len(body)),Form:authFormPin}
 for i:=0;i<len(body);i+=512 {
  p:=body[i:i+512];h,e:=l.s.casWrite(p);mustOK(t,e)
  rec.Pieces=append(rec.Pieces,authPiece{h,int64(len(p))})
 }
 rec.Gen++
 mustOK(t,l.s.authPublish(rec))
 first:=l.s.auth.ag.last
 for range 900 {rec.Gen++;mustOK(t,l.s.authPublish(rec)); if l.s.auth.ag.last!=first {break}}
 if l.s.auth.ag.last==first{t.Fatal("no genuine seal")}
 path:=l.s.agPath(first)
 file,e:=os.Open(path);mustOK(t,e);defer file.Close()
 raw,e:=os.ReadFile(path);mustOK(t,e)
 at:=int64(binary.LittleEndian.Uint64(raw[len(raw)-agTrailerLen:]))
 entries,end,ok:=agReadSeal(file,first,int64(len(raw)))
 if !ok||end!=int64(len(raw))||len(entries)<400 {t.Fatal("native seal shape",end,len(entries))}
 _,got,e:=l.s.GetObject("b","target")
 if e!=nil||!bytes.Equal(got,body) {t.Fatal("original content",e)}
 for _,n:=range []int{1,32,128,len(entries)} {
  fr:=entries[:n]
  control:=ma2154SealBytes(fr,at,0)
  if n==len(entries)&&!bytes.Equal(control,raw[at:]) {t.Fatal("stock actual file suffix")}
  for rep:=range 7 {
   for arm:=range 4 {
    mode:=(rep+arm)%4
    if !bytes.Equal(ma2154SealBytes(fr,at,mode),control) {t.Fatal("exact seal, CRC and trailer",n,mode)}
    count:=max(350,16384/max(n,1))
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    ts,cpu0:=time.Now(),ma2154CPU(t)
    var sum int
    for range count {sum+=len(ma2154SealBytes(fr,at,mode))}
    wall,cpu:=time.Since(ts).Nanoseconds(),ma2154CPU(t)-cpu0
    runtime.ReadMemStats(&b)
    if sum!=count*len(control){t.Fatal(sum)}
    t.Logf("MA2154 row entries=%d bytes=%d rep=%d mode=%d loops=%d alloc=%d cpu=%d wall=%d",n,len(control),rep,mode,count,b.TotalAlloc-a.TotalAlloc,cpu,wall)
   }
  }
 }
}
