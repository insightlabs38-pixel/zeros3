package main

import(
 "bytes"
 "crypto/sha256"
 "maps"
 "math/rand/v2"
 "os"
 "testing"
)
func TestMA1013SeedCatalog(t *testing.T){
 r:=rand.New(rand.NewPCG(21,130))
 src:=make([]byte,16<<10)
 for i:=range src{src[i]=byte(r.Uint32())}
 copy(src[8192:],src[:8192])
 for _,align:=range []int{1,2,4,8}{
  for _,stride:=range []int{1,3,4,16}{
   cfg:=gf2MatchConfig{stride:stride,alignments:align}
   want,a:=make(gf2Index),make(gf2Index)
   for _,v:=range [][2]int{{11,980},{500,3006},{2048,len(src)}}{
    ma1013StockRange(want,src,v[0],v[1],cfg)
    gf2IndexSourceRange(a,src,v[0],v[1],cfg)
   }
   if !maps.Equal(a,want){t.Fatal("catalog keys or offsets changed")}
  }
 }
}
func TestMA1013ReleasedBitPlanner(t *testing.T){
 for _,x:=range [][2]string{{"jq-1.6.tar.gz","jq-1.8.1.tar.gz"},{"release-1.28.0.tar.gz","release-1.29.4.tar.gz"}}{
  t.Run(x[0],func(t *testing.T){
   dir:="../../ma849/archives/"
   base,e:=os.ReadFile(dir+x[0]);mustOK(t,e)
   target,e:=os.ReadFile(dir+x[1]);mustOK(t,e)
   var source []repMember
   for i:=0;i<len(base);i+=32<<10{
    part:=base[i:min(i+(32<<10),len(base))]
    source=append(source,repMember{Role:repStored,SHA:sha256.Sum256(part),Size:int64(len(part))})
   }
   cfg:=gf2MatchConfig{alignments:8,stride:4,minimum:8,extendBack:true,relative:true}
   n,w,e:=ma1013StockPrepare(source,base,target,cfg);mustOK(t,e)
   m,p,e:=gf2PrepareNativePatch(source,base,target,cfg);mustOK(t,e)
   if n!=m||!bytes.Equal(w.record,p.record)||len(w.programs)!=len(p.programs){t.Fatal("stock bit-patch record changed")}
   for i,prog:=range p.programs{
    if !bytes.Equal(w.programs[i],prog){t.Fatal("stock frame program changed")}
    at:=i*bitPatchFrameSize
    b,e:=bitPatchApplyFrame(prog,min(bitPatchFrameSize,len(target)-at),len(base),func(a,n int)([]byte,error){return base[a:a+n],nil});mustOK(t,e)
    if !bytes.Equal(b,target[at:at+len(b)]){t.Fatal("held-out release did not restore")}
   }
  })
 }
}
