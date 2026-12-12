package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma1983CPU() time.Duration {
 var r syscall.Rusage
 if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1983VerifyCopyBuffer(t *testing.T){
 dir,err:=os.MkdirTemp(os.Getenv("MA1983_EXT4"),"verify-buffer-")
 if err!=nil{t.Fatal(err)}
 defer os.RemoveAll(dir)
 var sf syscall.Statfs_t
 if err=syscall.Statfs(dir,&sf);err!=nil||sf.Type!=0xef53{t.Fatalf("requires ext4: %v, type=%x",err,sf.Type)}
 source,err:=os.ReadFile(os.Getenv("MA1983_CORPUS"))
 if err!=nil||len(source)<2<<20{t.Fatal(err,len(source))}
 for _,lane:=range []struct{name string; n,size int}{
  {"small",384,2048},{"wide",5,1<<20},{"empty",64,0},
 }{
  artifact:=filepath.Join(dir,lane.name)
  image:=filepath.Join(artifact,backupImageDir)
  if err=os.MkdirAll(image,0755);err!=nil{t.Fatal(err)}
  var inventory, expected bytes.Buffer
  inventory.WriteString(backupInventoryHeader)
  for i:=range lane.n{
   name:=fmt.Sprintf("file-%05d",i)
   start:=(1371*i)%(len(source)-(1<<20))
   size:=lane.size
   if size>2048{size-=i*113}
   b:=source[start:start+size]
   if err=os.WriteFile(filepath.Join(image,name),b,0600);err!=nil{t.Fatal(err)}
   sum:=sha256.Sum256(b)
   fmt.Fprintf(&inventory,"%x %d %s\n",sum,size,name)
   fmt.Fprintf(&expected,"%s %x\n",name,sum)
  }
  if err=os.WriteFile(filepath.Join(artifact,backupInventoryName),inventory.Bytes(),0600);err!=nil{t.Fatal(err)}
  for p:=range 6{
   for step:=range 2{
    candidate:=(p+step)%2!=0
    var got bytes.Buffer
    f:=func(l backupInventoryLine){fmt.Fprintf(&got,"%s %x\n",l.path,l.sum)}
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    c:=ma1983CPU();now:=time.Now()
    if candidate{err=ma1983Verify(artifact,f)}else{err=checkBackupImage(artifact,f)}
    cpu,wall:=ma1983CPU()-c,time.Since(now);runtime.ReadMemStats(&b)
    if err!=nil||!bytes.Equal(got.Bytes(),expected.Bytes()){t.Fatalf("exact callback parity: %v",err)}
    t.Logf("MA1983 row %s pair=%d candidate=%v files=%d cpu_ns=%d wall_ns=%d alloc=%d",lane.name,p,candidate,lane.n,cpu.Nanoseconds(),wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
