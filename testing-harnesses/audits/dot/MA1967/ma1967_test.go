//go:build linux

package main

import (
 "bytes"
 "encoding/hex"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "syscall"
 "testing"
 "time"
)
func ma1967CPU(t *testing.T)int64{
 var r syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{t.Fatal(e)}
 return r.Utime.Nano()+r.Stime.Nano()
}
func TestMA1967RegionGraphReplay(t *testing.T){
 role,root,archive:=os.Getenv("MA1967_ROLE"),os.Getenv("MA1967_ROOT"),os.Getenv("MA1967_ARCHIVES")
 family:=os.Getenv("MA1967_FAMILY")
 if root==""||archive==""{t.Skip("requires exact baseline and candidate executables")}
 var names []string
 switch family{
 case "nginx":names=[]string{"nginx-1.24.0","nginx-1.26.3","nginx-1.28.0","nginx-1.28.3"}
 case "curl":names=[]string{"curl-8.14.1","curl-8.15.0","curl-8.16.0","curl-8.17.0"}
 default:t.Fatal("unknown replay family")
 }
 l:=&authLab{t:t,dir:filepath.Join(root,family),want:map[string][]byte{}}
 l.open();defer l.close()
 if role=="seed"{
  if e:=l.s.CreateBucket("b");e!=nil{t.Fatal(e)}
  refs:=map[string][]lr620File{}
  for i,name:=range names{
   for _,x:=range lr620Read(t,filepath.Join(archive,name+".tar.gz"),i){refs[x.n]=append(refs[x.n],x)}
  }
  var names []string
  for name,history:=range refs{
   if len(history)<3{continue}
   unique:=map[[32]byte]bool{}
   for _,x:=range history{unique[x.sum]=true}
   if len(unique)>=3{names=append(names,name)}
  }
  slices.SortFunc(names,func(a,b string)int{return bytes.Compare(refs[a][0].sum[:],refs[b][0].sum[:])})
  names=names[:min(24,len(names))]
  if len(names)<12{t.Fatal("insufficient release-file histories",family,len(names))}
  for _,name:=range names{
   for _,x:=range refs[name]{l.put(name,x.b)}
  }
  l.reclaim();l.exact("release corpus fixture")
  return
 }
 if role!="stock"&&role!="candidate"{t.Fatal("unknown replay role")}
 p:=df24NoCache(OptimizePolicy{Discovery:"region",Profile:"archive",
  AuthPolicy:AuthPolicy{Order:"oldest",Candidates:4,MaxBases:2,MaxDepth:1}})
 runtime.GC()
 var a,b runtime.MemStats
 runtime.ReadMemStats(&a)
 c:=ma1967CPU(t);now:=time.Now()
 g:=df24Graph(t,l.s,p)
 cpu:=ma1967CPU(t)-c;wall:=time.Since(now)
 runtime.ReadMemStats(&b)
 sig:=df24Sig(g)
 if g.rs==nil||g.disc.Features==0||g.encs==0{t.Fatal("expected a real nonempty region plan")}
 fmt.Printf("MA1967 row corpus=%s role=%s graph=%s features=%d encodes=%d cpu_ns=%d wall_ns=%d alloc=%d extraction_ms=%.6f rank_ms=%.6f verify_ms=%.6f\n",family,role,hex.EncodeToString(sig[:]),g.disc.Features,g.encs,cpu,wall.Nanoseconds(),b.TotalAlloc-a.TotalAlloc,1000*g.disc.ExtractSeconds,1000*g.disc.RankSeconds,1000*g.disc.VerifySeconds)
}
