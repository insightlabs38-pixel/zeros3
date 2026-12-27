package main
import(
 "bytes"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "runtime/pprof"
 "strings"
 "syscall"
)
type sample struct{Stage string;HeapAlloc,HeapInuse,HeapSys,HeapIdle,Sys,StackInuse uint64;Status map[string]string;Profile bool}
func main(){
 if len(os.Args)!=3{panic("owner source and output")}
 path,dir:=os.Args[1],os.Args[2]
 src,e:=os.ReadFile(path);if e!=nil{panic(e)}
 if fmt.Sprintf("%x",sha256.Sum256(src))!="83eb56a44ba0ebf9c3165ef94bf6343ba788b9ed236b9f558603864714831a2d"{panic("exact owner")}
 var rows []sample
 capture:=func(stage string){
  runtime.GC();var m runtime.MemStats;runtime.ReadMemStats(&m)
  b,e:=os.ReadFile("/proc/self/status");if e!=nil{panic(e)}
  status:=map[string]string{};for l:=range strings.SplitSeq(string(b),"\n"){k,v,ok:=strings.Cut(l,":");if ok&&(k=="VmRSS"||k=="RssAnon"||k=="RssFile"||k=="RssShmem"){status[k]=strings.TrimSpace(v)}}
  x:=sample{Stage:stage,HeapAlloc:m.HeapAlloc,HeapInuse:m.HeapInuse,HeapSys:m.HeapSys,HeapIdle:m.HeapIdle,Sys:m.Sys,StackInuse:m.StackInuse,Status:status}
  for _,kind:=range []string{"heap","procmem"}{p:=pprof.Lookup(kind);if p==nil{continue};f,e:=os.Create(filepath.Join(dir,stage+"-"+kind+".pprof"));if e!=nil{panic(e)};if e=p.WriteTo(f,0);e!=nil{panic(e)};if e=f.Close();e!=nil{panic(e)};if kind=="procmem"{x.Profile=true}}
  rows=append(rows,x)
 }
 capture("baseline")
 var live [][]byte;for i:=range 16{p:=make([]byte,4<<20);copy(p,src[(i*7311):(i*7311)+len(p)]);if !bytes.Equal(p,src[(i*7311):(i*7311)+len(p)]){panic("owned exact bytes")};live=append(live,p)}
 capture("live64");runtime.KeepAlive(live)
 for i:=range 8{live[i]=nil}
 capture("released32");runtime.KeepAlive(live)
 f,e:=os.Open(path);if e!=nil{panic(e)};mapped,e:=syscall.Mmap(int(f.Fd()),0,len(src),syscall.PROT_READ,syscall.MAP_SHARED);if e!=nil{panic(e)}
 if sha256.Sum256(mapped)!=sha256.Sum256(src){panic("actual file-mapped bytes")}
 capture("mapped");runtime.KeepAlive(live);runtime.KeepAlive(mapped)
 if e=syscall.Munmap(mapped);e!=nil{panic(e)};if e=f.Close();e!=nil{panic(e)}
 capture("unmapped");runtime.KeepAlive(live);runtime.KeepAlive(src)
 out,e:=json.MarshalIndent(rows,""," ");if e!=nil{panic(e)};fmt.Println(string(out))
}
