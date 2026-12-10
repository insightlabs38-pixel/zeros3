package main

import(
 "bytes"
 "crypto/sha256"
 "encoding/binary"
 "io"
 "math/rand/v2"
 "os"
 "sort"
 "testing"
)
type lrBitFrame struct{data []byte;plain [32]byte}
type lrBitRange struct{off,n int}
type lrBitMeasure struct{leaf,program,replay,reads int}
func lrBitP95(nums []int)int{
 sort.Ints(nums)
 return nums[(len(nums)*95+99)/100-1]
}
func lrBitChunks(t *testing.T,src []byte)(ends []int,rs []repMember){
 t.Helper()
 c:=newCDCChunker(bytes.NewReader(src));defer c.release()
 off:=0
 for{
  b,e:=c.nextView();if e==io.EOF{break};mustOK(t,e)
  off+=len(b);ends=append(ends,off)
  rs=append(rs,repMember{Role:repStored,SHA:sha256.Sum256(b),Size:int64(len(b))})
 }
 return
}
func TestLRBitPatchGranularity(t *testing.T){
 for _,q:=range []struct{family,base,target string}{
  {"jq","jq-1.7.tar.gz","jq-1.8.1.tar.gz"},
  {"nginx","release-1.26.3.tar.gz","release-1.29.4.tar.gz"},
  {"curl","curl-8_10_1.tar.gz","curl-8_17_0.tar.gz"},
 }{
  t.Run(q.family,func(t *testing.T){
   dir:="../../ma849/archives/"
   base,e:=os.ReadFile(dir+q.base);mustOK(t,e)
   target,e:=os.ReadFile(dir+q.target);mustOK(t,e)
   ends,members:=lrBitChunks(t,base)
   var seeds [3][]lrBitRange
   dist:=rand.New(rand.NewPCG(398,21))
   for j,n:=range []int{100,4096,65536}{
    for i:=range 160{
     a:=dist.IntN(len(target)-n+1)
     if (i%4)==0{a=min(len(target)-n,max(0,((a+32767)/32768)*32768-min(n/2,31)))}
     seeds[j]=append(seeds[j],lrBitRange{a,n})
    }
   }
   for _,stride:=range []int{4,2}{
    cfg:=gf2MatchConfig{alignments:8,stride:stride,minimum:8,extendBack:true,relative:true}
    idx:=ma1009Index(base,target,cfg,2)
    for _,unit:=range []int{32768,16384,8192,4096}{
     frames:=make([]lrBitFrame,0,(len(target)+unit-1)/unit)
     shape:=repObject{Kind:repKindBitPatch,Size:int64(len(target)),Members:append([]repMember(nil),members...)}
     shape.Recipe=binary.AppendUvarint(nil,uint64(len(members)))
     var p gf2NativePatch
     for a:=0;a<len(target);a+=unit{
      data:=target[a:min(len(target),a+unit)]
      prog,_:=gf2FrameProgram(base,data,idx,cfg)
      h,n:=sha256.Sum256(prog),sha256.Sum256(data)
      frames=append(frames,lrBitFrame{prog,n})
      p.programs=append(p.programs,prog)
      shape.Members=append(shape.Members,repMember{Role:repStored,SHA:h,Size:int64(len(prog))})
      shape.Recipe=append(shape.Recipe,n[:]...)
      exact,e:=bitPatchApplyFrame(prog,len(data),len(base),func(a,n int)([]byte,error){return base[a:a+n],nil});mustOK(t,e)
      if !bytes.Equal(exact,data){t.Fatal("frame model changed original bytes")}
     }
     // Marshal counts the same field geometry, but this counterfactual is
     // intentionally not an accepted native record for non-incumbent sizes.
     record,e:=shape.marshal();mustOK(t,e);p.record=record
     t.Logf("LRBP storage=%s stride=%d frame=%d frames=%d bytes=%d owned=%d",q.family,stride,unit,len(frames),len(record),p.ownBytes())
     for j,qs:=range seeds{
      var src,progs,recon,calls []int
      for _,r:=range qs{
       c:=lrBitMeasure{}
       var got []byte
       seen:=make([]bool,len(ends))
       for i:=r.off/unit;i*unit<r.off+r.n;i++{
        from,to:=i*unit,min((i+1)*unit,len(target))
        f:=frames[i]
        c.program+=len(f.data);c.replay+=to-from
        body,e:=bitPatchApplyFrame(f.data,to-from,len(base),func(a,n int)([]byte,error){
         first,last:=sort.SearchInts(ends,a+1),sort.SearchInts(ends,a+n)
         for k:=first;k<=last;k++{if !seen[k]{seen[k]=true;c.leaf+=int(members[k].Size);c.reads++}}
         return base[a:a+n],nil
        });mustOK(t,e)
        if sha256.Sum256(body)!=f.plain{t.Fatal("frame digest mismatch")}
        got=append(got,body[max(from,r.off)-from:min(to,r.off+r.n)-from]...)
       }
       if !bytes.Equal(got,target[r.off:r.off+r.n]){t.Fatal("authenticated clipped bytes mismatch")}
       src=append(src,c.leaf);progs=append(progs,c.program);recon=append(recon,c.replay);calls=append(calls,c.reads)
      }
      t.Logf("LRBP query=%s stride=%d frame=%d lane=%d leaf95=%d program95=%d replay95=%d reads95=%d",q.family,stride,unit,j,lrBitP95(src),lrBitP95(progs),lrBitP95(recon),lrBitP95(calls))
     }
    }
   }
  })
 }
}
