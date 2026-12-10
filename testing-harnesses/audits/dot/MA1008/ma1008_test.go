package main

import(
 "bytes"
 "crypto/sha256"
 "os"
 "runtime"
 "sync/atomic"
 "syscall"
 "testing"
 "time"
)
var ma1008Mode atomic.Int64
func ma1008CPU()int64{
 var u syscall.Rusage
 if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&u);e!=nil{panic(e)}
 return (u.Utime.Sec+u.Stime.Sec)*1e6+u.Utime.Usec+u.Stime.Usec
}
func TestMA1008NativeBitPlanner(t *testing.T){
 cases:=[]struct{label,first,second string;shift bool}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz",false},
  {"nginx","release-1.26.3.tar.gz","release-1.28.0.tar.gz",false},
  {"shifted-control","jq-1.7.tar.gz","",true},
 }
 for _,row:=range cases{
  t.Run(row.label,func(t *testing.T){
   root:="../../ma849/archives/"
   base,e:=os.ReadFile(root+row.first);mustOK(t,e)
   var target []byte
   if row.shift{
    base=base[:min(len(base),700<<10)]
    target=make([]byte,len(base)-1)
    for i:=range target{target[i]=base[i]>>5|base[i+1]<<3}
    for i:=32000;i<len(target);i+=16000{copy(target[i:],[]byte("intentional metadata edit"))}
   }else{target,e=os.ReadFile(root+row.second);mustOK(t,e)}
   var members []repMember
   for i:=0;i<len(base);i+=32<<10{
    b:=base[i:min(len(base),i+(32<<10))]
    members=append(members,repMember{Role:repStored,SHA:sha256.Sum256(b),Size:int64(len(b))})
   }
   cfg:=gf2MatchConfig{alignments:8,stride:4,minimum:8,extendBack:true,relative:true}
   arms:=[]int64{0,1,2,4,8,15,16}
   var reference gf2NativePatch
   var refCopies int64
   for r:=range 4{for i:=range arms{
    arm:=arms[(i+r)%len(arms)]
    ma1008Mode.Store(arm)
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    c,w:=ma1008CPU(),time.Now()
    copied,p,e:=gf2PrepareNativePatch(members,base,target,cfg)
    elapsed,cpu:=time.Since(w),ma1008CPU()-c
    runtime.ReadMemStats(&b);mustOK(t,e)
    if r==0&&arm==0{reference,refCopies=p,copied}
    if copied!=refCopies||!bytes.Equal(p.record,reference.record)||len(p.programs)!=len(reference.programs){t.Fatal("bit patch record or selected count changed")}
    for i,prog:=range p.programs{
     if !bytes.Equal(prog,reference.programs[i]){t.Fatalf("exact stored program changed, frame %d",i)}
     a:=i*bitPatchFrameSize
     out,e:=bitPatchApplyFrame(prog,min(bitPatchFrameSize,len(target)-a),len(base),func(a,n int)([]byte,error){return base[a:a+n],nil})
     mustOK(t,e)
     if !bytes.Equal(out,target[a:a+len(out)]){t.Fatal("frame output differs")}
    }
    t.Logf("MA1008 native=%s round=%d arm=%d cpu=%d wall=%d B=%d N=%d copied=%d record=%x src=%x target=%x",row.label,r,arm,cpu,elapsed.Microseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,copied,sha256.Sum256(p.record),sha256.Sum256(base),sha256.Sum256(target))
   }}
  })
 }
 ma1008Mode.Store(0)
}
