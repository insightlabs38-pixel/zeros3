package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma4088Mode int

type ma4088Request struct{ID [32]byte;Off int64; N int}
type ma4088Log struct{*repMem; requests []ma4088Request}
func (s *ma4088Log) ReadAt(id [32]byte,p []byte,off int64)(int,error){
 s.requests=append(s.requests,ma4088Request{id,off,len(p)})
 return s.repMem.ReadAt(id,p,off)
}

func TestMA4088PlaneRange(t *testing.T){
 defer func(){ma4088Mode=0}()
 data,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_LR964_DIR"),"data","olmo-mlp.raw"))
 mustOK(t,e)
 if fmt.Sprintf("%x",sha256.Sum256(data))!="0670b5b42b05c7330b0944dd3f5ef2e0a1fb3ef50f9078a1a7cffbb368aa6c7a"{t.Fatal("wrong sample")}
 for _,shape:=range []string{"copy","planes","xor","mixed"}{
  t.Run(shape,func(t *testing.T){
   const w,elem=2,repModelWindow/2
   mem:=newRepMem()
   src:=&ma4088Log{repMem:mem}
   env:=&repEnv{Src:src,Limits:repProdLimits}
   raw:=append(bytes.Clone(data),data[:(92<<10)+18]...)
   anchor:=bytes.Clone(raw)
   for i:=31;i<len(anchor);i+=509{anchor[i]^=44}
   op:=repMDModelOp{Tag:repMDopCopy,M:0}
   members:=[]repMember{{Role:repStored,SHA:mem.put(raw),Size:int64(len(raw))}}
   switch shape{
    case "planes","mixed":
     op=repMDModelOp{Tag:repMDopPlanes,Res:0,W:w,E:elem}
     members[0].SHA=mem.put(repMDPlaneChunks(raw,w,elem))
    case "xor":
     residual:=bytes.Clone(raw)
     for i:=range residual{residual[i]^=anchor[i]}
     members[0].SHA=mem.put(repMDPlaneChunks(residual,w,elem))
     op=repMDModelOp{Tag:repMDopXORPlanes,Res:0,Base:1,W:w,E:elem}
     members=append(members,repMember{Role:repStored,SHA:mem.put(anchor),Size:int64(len(anchor))})
   }
   ops:=[]repMDModelOp{op}
   if shape=="mixed"{
    head:=[]byte("unaligned-outer-metadata")
    members=append(members,repMember{Role:repStored,SHA:mem.put(head),Size:int64(len(head))})
    ops=append([]repMDModelOp{{Tag:repMDopCopy,M:1}},ops...)
    raw=append(bytes.Clone(head),raw...)
   }
   rep:=&repObject{Kind:repKindModel,Size:int64(len(raw)),Members:members,Recipe:repMDBuildModelRecipe(ops)}
   queries:=[][2]int64{{0,0},{0,4096},{1,4096},{repModelWindow-3,4096},{repModelWindow-16,128},{0,512<<10},
    {19,512<<10},{int64(len(raw))-317,317}}
   var requestBaseline []ma4088Request
   var chargeBaseline [3]int64
   n:=5
   if testRace{n=1}
   repeats:=12
   if testRace{repeats=1}
   for round:=range n{
    for a:=range 4{
     m:=(round+a)%4
     ma4088Mode=m
     src.requests=nil
     var ms0,ms1 runtime.MemStats
     runtime.ReadMemStats(&ms0)
     start:=time.Now()
     var charge [3]int64
     for range repeats{
      c:=env.call([32]byte{},rep,1,nil,nil)
      for _,q:=range queries{
       out,e:=repMDReadModelRange(c,q[0],q[1])
       mustOK(t,e)
       if !bytes.Equal(out,raw[q[0]:q[0]+q[1]]){t.Fatal("incorrect model range",shape,q)}
      }
      w:=c.decodeWork()
      charge[0]+=w.steps.Load();charge[1]+=w.bytes.Load();charge[2]+=w.metadata.Load()
     }
     ns:=time.Since(start).Nanoseconds()
     runtime.ReadMemStats(&ms1)
     if round==0&&a==0{requestBaseline=slices.Clone(src.requests);chargeBaseline=charge
     }else if !slices.Equal(requestBaseline,src.requests)||chargeBaseline!=charge{t.Fatal("source or work changed",shape,m)}
     t.Logf("MA4088 %s round=%d arm=%d reads=%d ns=%d alloc=%d calls=%d",shape,round,m,len(src.requests),ns,ms1.TotalAlloc-ms0.TotalAlloc,ms1.Mallocs-ms0.Mallocs)
    }
   }
   t.Logf("MA4088 exact: %s result, source offsets and charged work",shape)
  })
 }
}
