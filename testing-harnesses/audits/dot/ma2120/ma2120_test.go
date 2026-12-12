//go:build linux
package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "encoding/hex"
 "fmt"
 "os"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma2120CPU(t *testing.T)int64 {
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil {t.Fatal(e)}
 return r.Stime.Nano()+r.Utime.Nano()
}

func TestMA2120SealWriterHashReads(t *testing.T) {
 splitJournalWriter(t)
 defer ma2120Mode.Store(0)
 for _,n:=range []int{300,2400}{
  t.Run(fmt.Sprint(n),func(t *testing.T){
   ma2120Mode.Store(0)
   l:=newAuthLab(t)
   var keys []string
   var seed [16]byte
   for i:=0;i<n;i++ {
    key:=fmt.Sprintf("seal-%04d",i)
    if n>300 {
      var data []byte
      binary.LittleEndian.PutUint64(seed[:8],uint64(i))
      for j:=0;j<15;j++ {
       binary.LittleEndian.PutUint64(seed[8:],uint64(j))
       h:=sha256.Sum256(seed[:]);data=append(data,h[:]...)
      }
      key+="-"+hex.EncodeToString(data)
    }
    l.put(key,[]byte("exact local journal survivor"))
    keys=append(keys,key)
   }
   if e:=l.s.nsConsolidate(true);e!=nil {t.Fatal(e)}
   l.close()
   var ref [][]byte
   var refDesc []byte
   for rep:=0;rep<5;rep++ {
    for arm:=0;arm<4;arm++ {
     mode:=int32((rep+arm)%4)
     t.Run(fmt.Sprintf("%d-%d",rep,mode),func(t *testing.T){
      dir:=t.TempDir()
      if e:=os.CopyFS(dir,os.DirFS(l.dir));e!=nil {t.Fatal("identical unsealed input",e)}
      s,e:=OpenStore(dir)
      if e!=nil{t.Fatal(e)}
      ma2120Mode.Store(mode)
      runtime.GC()
      var a,b runtime.MemStats
      runtime.ReadMemStats(&a)
      start,cpu0:=time.Now(),ma2120CPU(t)
      result,e:=s.maintainJournalSeal(1)
      cpu,wall:=ma2120CPU(t)-cpu0,time.Since(start).Nanoseconds()
      runtime.ReadMemStats(&b)
      if e!=nil||result.NewSegments!=1 {s.Close();t.Fatal("actual seal",result,e)}
      state:=s.journal.log.st.Load()
      d:=state.desc.encode()
      if refDesc==nil{refDesc=d}
      if !bytes.Equal(refDesc,d){s.Close();t.Fatal("exact same sealed descriptor")}
      for i,seg:=range state.segs {
        raw,e:=os.ReadFile(seg.path)
        if e!=nil{s.Close();t.Fatal(e)}
        if len(ref)<=i{ref=append(ref,raw)}
        if !bytes.Equal(ref[i],raw){s.Close();t.Fatal("exact same physical segment")}
      }
      t.Logf("MA2120 row objects=%d rep=%d mode=%d segment_bytes=%d alloc=%d cpu=%d wall=%d",n,rep,mode,result.NewStored,b.TotalAlloc-a.TotalAlloc,cpu,wall)
      if e=s.Close();e!=nil {t.Fatal(e)}
      s,e=OpenStore(dir)
      if e!=nil{t.Fatal(e)}
      defer s.Close()
      for _,k:=range []string{keys[0],keys[n/2],keys[n-1]}{
        _,b,e:=s.GetObject("b",k)
        if e!=nil||!bytes.Equal(b,l.want[k]){t.Fatal("reopened exact object",k,e)}
      }
     })
    }
   }
  })
 }
}
