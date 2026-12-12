package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "syscall"
 "testing"
 "time"
)

func ma1985CPU()time.Duration{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1985ReadInventoryWork(t *testing.T){
 corpus,e:=os.ReadFile(os.Getenv("MA1985_CORPUS"));if e!=nil||len(corpus)<2<<20{t.Fatal(e,len(corpus))}
 for _,lane:=range []string{"simple","nested-long","one-very-long"}{
  var names []string
  for i:=range 4096{
   x:=fmt.Sprintf("file-%05d",i)
   if lane=="nested-long"{x=fmt.Sprintf("tiers/%s/%04d/nested/archive/blob-%08d-%s",[]string{"cold","hot","warm"}[i%3],i/3,i,strings.Repeat("part-",i%73))}
   if lane=="one-very-long"{x+=strings.Repeat("a",4020-i%200)}
   names=append(names,x)
  }
  slices.SortFunc(names,backupPathCompare)
  var raw bytes.Buffer
  raw.WriteString(backupInventoryHeader)
  var size int64
  for i,x:=range names{
   a,z:=(i*29713)%(len(corpus)-4096),(i*173)%4096
   d:=sha256.Sum256(corpus[a:a+z])
   fmt.Fprintf(&raw,"%x %d %s\n",d,z,x);size+=int64(z)
  }
  path:=filepath.Join(t.TempDir(),"inventory")
  if e=os.WriteFile(path,raw.Bytes(),0600);e!=nil{t.Fatal(e)}
  expected:=sha256.Sum256(raw.Bytes())
  var ref []backupInventoryLine
  _,_,e=readBackupInventory(path,func(l backupInventoryLine)error{ref=append(ref,l);return nil})
  if e!=nil||len(ref)!=len(names){t.Fatal(e,len(ref),len(names))}
  for p:=range 6{
   for k:=range 2{
    next:=(p+k)%2!=0
    var a,b runtime.MemStats
    runtime.GC(); runtime.ReadMemStats(&a)
    c:=ma1985CPU()
    var i int; var n int64
    got,extent,err:=ma1985Read(path,func(l backupInventoryLine)error{
     if l!=ref[i]{return fmt.Errorf("matching callback %d",i)};i++;n+=l.size;return nil
    },next)
    cpu:=ma1985CPU()-c;runtime.ReadMemStats(&b)
    if err!=nil||got!=expected||extent!=int64(raw.Len())||i!=len(names)||n!=size{t.Fatalf("result %v %d %d",err,i,n)}
    t.Logf("MA1985 row %s pair=%d lean=%t rows=%d bytes=%d cpu_ns=%d alloc=%d",lane,p,next,i,raw.Len(),cpu.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
