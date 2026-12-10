package main

import(
 "bytes"
 "compress/gzip"
 "crypto/sha256"
 "os"
 "runtime"
 "testing"
 "time"
)
func ma1014Gzip(t *testing.T,x []byte)[]byte{
 t.Helper()
 var b bytes.Buffer
 z,e:=gzip.NewWriterLevel(&b,gzip.NoCompression);mustOK(t,e)
 _,e=z.Write(x);mustOK(t,e)
 mustOK(t,z.Close())
 return b.Bytes()
}
func TestMA1014FilterHoldout(t *testing.T){
 dir:="../../ma849/archives/"
 for _,row:=range []struct{kind,src,dst string}{
  {"curl","curl-8_10_1.tar.gz","curl-8_17_0.tar.gz"},
  {"unrelated","jq-1.6.tar.gz","release-1.29.4.tar.gz"},
  {"stored-dense","",""},
  {"small-gzip","",""},
 }{
  t.Run(row.kind,func(t *testing.T){
   var base,target []byte
   if row.src!=""{
    var e error
    base,e=os.ReadFile(dir+row.src);mustOK(t,e)
    target,e=os.ReadFile(dir+row.dst);mustOK(t,e)
   }else{
    src,e:=os.ReadFile("../../df6566/pristine/zeros3.go");mustOK(t,e)
    n:=720<<10
    if row.kind=="small-gzip"{n=42<<10}
    src=src[:n]
    b:=bytes.Clone(src)
    for i:=13;i<len(b);i+=9837{copy(b[i:],[]byte("controlled compressed source edit"))}
    base,target=ma1014Gzip(t,src),ma1014Gzip(t,b)
   }
   var members []repMember
   for i:=0;i<len(base);i+=32<<10{
    b:=base[i:min(i+(32<<10),len(base))]
    members=append(members,repMember{Role:repStored,SHA:sha256.Sum256(b),Size:int64(len(b))})
   }
   cfg:=gf2MatchConfig{alignments:8,stride:4,minimum:8,extendBack:true,relative:true}
   arms:=[]int64{0,2,16,18}
   var reference gf2NativePatch
   var copies int64
   for round:=range 4{for j:=range arms{
    arm:=arms[(round+j)%len(arms)]
    ma1009Mode.Store(arm)
    runtime.GC()
    var a,b runtime.MemStats
    runtime.ReadMemStats(&a)
    c,w:=ma1009CPU(),time.Now()
    n,p,e:=gf2PrepareNativePatch(members,base,target,cfg)
    dur,cpu:=time.Since(w),ma1009CPU()-c
    runtime.ReadMemStats(&b);mustOK(t,e)
    if round==0&&arm==0{reference,copies=p,n}
    if n!=copies||!bytes.Equal(p.record,reference.record)||len(p.programs)!=len(reference.programs){t.Fatal("target gate changed recipe")}
    for ix,f:=range p.programs{
     if !bytes.Equal(f,reference.programs[ix]){t.Fatal("target gate changed selected source")}
     off:=ix*bitPatchFrameSize
     restored,e:=bitPatchApplyFrame(f,min(bitPatchFrameSize,len(target)-off),len(base),func(a,c int)([]byte,error){return base[a:a+c],nil});mustOK(t,e)
     if !bytes.Equal(restored,target[off:off+len(restored)]){t.Fatal("released bytes differ")}
    }
    t.Logf("MA1014 native=%s round=%d arm=%d cpu=%d wall=%d B=%d N=%d index=%d copied=%d record=%x src=%x target=%x",row.kind,round,arm,cpu,dur.Microseconds(),b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs,ma1009Keys.Load(),n,sha256.Sum256(p.record),sha256.Sum256(base),sha256.Sum256(target))
   }}
  })
 }
 ma1009Mode.Store(0)
}
