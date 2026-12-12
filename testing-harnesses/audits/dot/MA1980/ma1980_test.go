//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "reflect"
 "syscall"
 "runtime"
 "testing"
 "time"
)
func ma1980OK(t *testing.T,e error){t.Helper();if e!=nil{t.Fatal(e)}}
func ma1980CPU(t *testing.T)int64{
 var r syscall.Rusage
 ma1980OK(t,syscall.Getrusage(syscall.RUSAGE_SELF,&r))
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA1980BackupCaptureWorkspace(t *testing.T){
 corpus,e:=os.ReadFile(os.Getenv("MA1980_CORPUS"));ma1980OK(t,e)
 root,e:=os.MkdirTemp(".","backup-workspace-");ma1980OK(t,e);defer os.RemoveAll(root)
 var fs syscall.Statfs_t;ma1980OK(t,syscall.Statfs(root,&fs))
 if fs.Type!=0xef53{t.Fatal("sparse copy fixture requires ext4 backing storage",fs.Type)}
 for _,lane:=range []string{"metadata","mixed-sparse"}{
 t.Run(lane,func(t *testing.T){
  source:=filepath.Join(root,lane)
  for j:=range 8{ma1980OK(t,os.MkdirAll(filepath.Join(source,fmt.Sprintf("d%02d",j)),0755))}
  n:=192
  for i:=range n{
   size:=max(1,(i*193)%4096)
   if i%17==0{size=0}
   off:=(i*4791)%(len(corpus)-4096)
   file:=filepath.Join(source,fmt.Sprintf("d%02d/item-%05d",i%8,i))
   ma1980OK(t,os.WriteFile(file,corpus[off:off+size],0600))
  }
  if lane=="mixed-sparse"{
   for i:=range 6{
    file:=filepath.Join(source,fmt.Sprintf("hole-%d",i))
    fd,e:=os.Create(file);ma1980OK(t,e)
    ma1980OK(t,fd.Truncate((15<<20)+int64(i*37)))
    if i%2==0{
     _,e=fd.WriteAt(corpus[:4096],0);ma1980OK(t,e)
     _,e=fd.WriteAt(corpus[4096:8192],13<<20);ma1980OK(t,e)
    }
    ma1980OK(t,fd.Sync());ma1980OK(t,fd.Close())
   }
   ma1980OK(t,os.WriteFile(filepath.Join(source,"dense"),corpus[:1200000],0600))
  }
  var ref captureStats
  var refInv [32]byte
  for rep:=range 4{
   for step:=range 2{
    mode:=(rep+step)%2
    dest:=filepath.Join(root,fmt.Sprintf("copy-%s-%02d-%d",lane,rep,mode))
    var inv bytes.Buffer
    runtime.GC()
    var a,b runtime.MemStats;runtime.ReadMemStats(&a)
    c:=ma1980CPU(t);now:=time.Now()
    var stat captureStats
    var e error
    if mode==0{stat,e=captureStore(source,dest,&inv,nil)}else{stat,e=ma1980Capture(source,dest,&inv,nil)}
    cpu:=ma1980CPU(t)-c;wall:=time.Since(now);runtime.ReadMemStats(&b);ma1980OK(t,e)
    sum:=sha256.Sum256(inv.Bytes())
    if rep==0&&step==0{ref,refInv=stat,sum}else if !reflect.DeepEqual(ref,stat)||sum!=refInv{t.Fatal("captured inventory or extent allocation changed",lane,mode)}
    if lane=="mixed-sparse"{
     for _,name:=range []string{"hole-0","hole-1","dense"}{
      a,e:=os.Open(filepath.Join(source,name));ma1980OK(t,e)
      b,e:=os.Open(filepath.Join(dest,name));ma1980OK(t,e)
      ha,hb:=sha256.New(),sha256.New();_,e=io.Copy(ha,a);ma1980OK(t,e);_,e=io.Copy(hb,b);ma1980OK(t,e)
      a.Close();b.Close()
      if !bytes.Equal(ha.Sum(nil),hb.Sum(nil)){t.Fatal("exact logical file digest changed",name)}
     }
    }
    t.Logf("MA1980 row lane=%s mode=%d rep=%d files=%d logical=%d allocated_ext4=%d cpu_ns=%d wall_ns=%d process_alloc=%d",lane,mode,rep,stat.Files,stat.Bytes,stat.Allocated,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc)
    ma1980OK(t,os.RemoveAll(dest))
   }
  }
 })
 }
}
