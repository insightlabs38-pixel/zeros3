package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "runtime"
 "syscall"
 "testing"
 "time"
)

func ma1981CPU() time.Duration {
 var r syscall.Rusage
 if err:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);err!=nil{panic(err)}
 return time.Duration(r.Utime.Nano()+r.Stime.Nano())
}
func TestMA1981BackupVerifySparse(t *testing.T){
 base,err:=os.MkdirTemp(os.Getenv("MA1981_EXT4"),"verify-sparse-")
 if err!=nil{t.Fatal(err)};defer os.RemoveAll(base)
 var sf syscall.Statfs_t
 if err=syscall.Statfs(base,&sf);err!=nil||sf.Type!=0xef53{t.Fatalf("requires ext4: %v type=%x",err,sf.Type)}
 data,err:=os.ReadFile(os.Getenv("MA1981_CORPUS"))
 if err!=nil||len(data)<1<<20{t.Fatal(err,len(data))}
 for _,class:=range []string{"dense","sparse","hole-only","small"}{
  root:=filepath.Join(base,class)
  image:=filepath.Join(root,backupImageDir)
  if err=os.MkdirAll(image,0755);err!=nil{t.Fatal(err)}
  var inv, exp bytes.Buffer
  inv.WriteString(backupInventoryHeader)
  var disk, logical int64
  for i:=0;i<3;i++{
   n:=int64(24<<20)+int64(1287+i)
   if class=="dense"{n=int64(4<<20)+int64(961+i)}
   if class=="small"{n=int64(1937+i)}
   name:=fmt.Sprintf("file-%02d",i); path:=filepath.Join(image,name)
   f,e:=os.Create(path)
   if e!=nil{t.Fatal(e)}
   if e=f.Truncate(n);e!=nil{t.Fatal(e)}
   if class=="dense"||class=="small"{
    for off:=int64(0);off<n;{
     b:=data[:min(n-off,1<<20)]
     if _,e=f.WriteAt(b,off);e!=nil{t.Fatal(e)}
     off+=int64(len(b))
    }
   }
   if class=="sparse"{
    for _,off:=range []int64{1711,4<<20,(11<<20)+819,n-7873} {
     if _,e=f.WriteAt(data[i*131:i*131+2563],off);e!=nil{t.Fatal(e)}
    }
   }
   if e=f.Sync();e!=nil{t.Fatal(e)}
   h:=sha256.New();if _,e=io.Copy(h,f);e!=nil{t.Fatal(e)}
   if e=f.Close();e!=nil{t.Fatal(e)}
   fmt.Fprintf(&inv,"%x %d %s\n",h.Sum(nil),n,name)
   fmt.Fprintf(&exp,"%x %d %s\n",h.Sum(nil),n,name)
   disk+=allocatedBytes(path);logical+=n
  }
  if err=os.WriteFile(filepath.Join(root,backupInventoryName),inv.Bytes(),0600);err!=nil{t.Fatal(err)}
  if err=checkBackupImage(root,nil);err!=nil{t.Fatal(err)}
  for p:=0;p<4;p++{
   for k:=0;k<2;k++{
    candidate:=(p+k)%2!=0
    var n int64;var got bytes.Buffer
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    c:=ma1981CPU()
    start:=time.Now()
    err=ma1981Verify(root,func(l backupInventoryLine){fmt.Fprintf(&got,"%x %d %s\n",l.sum,l.size,l.path)},candidate,&n)
    elapsed, cpu:=time.Since(start),ma1981CPU()-c; runtime.ReadMemStats(&b)
    if err!=nil||!bytes.Equal(got.Bytes(),exp.Bytes()){t.Fatalf("exact parity: %v",err)}
    if (!candidate||class=="dense"||class=="small")&&n!=logical{t.Fatalf("dense bytes %d != %d",n,logical)}
    if candidate&&class=="hole-only"&&n!=0{t.Fatalf("holes read: %d",n)}
    if candidate&&class=="sparse"&&(n<3*4*2563||n>disk){t.Fatalf("sparse source %d disk %d",n,disk)}
    t.Logf("MA1981 row %s pair=%d candidate=%v source=%d logical=%d disk=%d cpu_ns=%d wall_ns=%d alloc=%d",class,p,candidate,n,logical,disk,cpu.Nanoseconds(),elapsed.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
   }
  }
 }
}
