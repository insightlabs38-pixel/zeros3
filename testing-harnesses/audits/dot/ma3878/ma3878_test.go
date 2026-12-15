package main
import (
 "bytes"
 "context"
 "fmt"
 "testing"
)
var ma3858Mode int

func TestMA3878SharedExtent(t *testing.T) {
 defer func(){ma3858Mode=0}()
 lab:=newAuthLab(t)
 type witness struct { data []byte; sha [32]byte }
 var ws [4]witness
 for i:=range ws {
   blocks:=repTestBlocks(24,26<<10,3878+int64(i/2))
   raw:=repTestCAR(blocks)
   if i%2==1{raw=repTestCARv2(raw,blocks)}
   key:=fmt.Sprintf("base-%d.car",i)
   lab.put(key,raw)
   local:=map[[32]byte][]byte{}
   root,_,e:=lab.s.repConstructMem(lab.man(key),bytes.NewReader(raw),nil,0,true,local)
   mustOK(t,e)
   rep,e:=unmarshalRep(local[root.Rep],repProdLimits);mustOK(t,e)
   if rep.Kind!=repKindCAR {t.Fatal("fixture did not choose CAR")}
   mustOK(t,lab.s.repStageMem(root,local))
   sha:=sha256Sum(raw);old,e:=lab.s.authLoad(sha);mustOK(t,e)
   gen:=uint64(1);if old!=nil{gen=old.Gen+1}
   b:=&authRecord{SHA:sha,Size:int64(len(raw)),Gen:gen,Form:authFormRep,Root:root}
   _,_,e=lab.s.authProveContext(context.Background(),b,nil,0);mustOK(t,e)
   mustOK(t,lab.s.authPublish(b))
   ws[i]=witness{raw,sha}
 }
 lab.s.SetAuthorityCache(0)
 for _,shape:=range []string{"clustered","alternating-shared","alternating-disjoint"}{
  t.Run(shape,func(t *testing.T){
   var fetched [3]int64
   for arm,mode:=range []int{3,4,5}{
    ma3858Mode=mode
    ctx:=lab.s.newAuthCtx();defer ctx.close()
    ctx.ranged,ctx.sparse,ctx.structuredRange=true,true,true
    var bodies [4]*authRepBody
    for i,w:=range ws{
     b,_,e:=ctx.body(w.sha,int64(len(w.data)),1);mustOK(t,e)
     var yes bool
     bodies[i],yes=b.(*authRepBody);if !yes{t.Fatal("missing native body")}
    }
    var out [128]byte
    for j:=range 128 {
      i:=j/32
      if shape=="alternating-shared"{i=j%2}
      if shape=="alternating-disjoint"{i=j%2*2}
      off:=int64(2048+128*(j%4))
      mustOK(t,authReadFull(bodies[i],out[:],off))
      if !bytes.Equal(out[:],ws[i].data[off:off+128])||bodies[i].data!=nil{t.Fatal("verified selective replay changed")}
    }
    var per int
    for _,b:=range bodies{
     n:=cap(b.ma3858Data);if n>256<<10{t.Fatal("base bound")};per+=n
    }
    shared:=cap(ctx.ma3878Data)
    if (mode==3&&(per!=0||shared!=0))||(mode==4&&(per==0||shared!=0))||(mode==5&&(per!=0||shared==0||shared>256<<10)){t.Fatal("slot accounting")}
    fetched[arm]=ctx.fetched
    t.Logf("MA3878 price shape=%s arm=%d fetch=%d body-held=%d context-held=%d",shape,mode,ctx.fetched,per,shared)
   }
   if fetched[1]>=fetched[0]||fetched[2]>fetched[0]{t.Fatal("verified reuse unexpectedly prices more bytes")}
   t.Logf("MA3878 exact: %s uses authenticated bytes with measured retention",shape)
  })
 }
}
