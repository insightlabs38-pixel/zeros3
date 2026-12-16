package main

import (
 "bytes"
 "crypto/sha256"
 "encoding/hex"
 "encoding/json"
 "math/rand/v2"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "slices"
 "testing"
 "time"
)

var ma4094Mode int

func TestMA4094LiteralShareFrameGate(t *testing.T){
 defer func(){ma4094Mode=0}()
 dir:=os.Getenv("ZEROS3_LR970_DIR")
 rb,e:=os.ReadFile(filepath.Join(dir,"manifest.json"));mustOK(t,e)
 type elt struct{Family,Role,File,Sha256 string;Step int}
 var ss []elt
 mustOK(t,json.Unmarshal(rb,&ss))
 chunks:=map[string]map[int][]byte{}
 for _,x:=range ss{
  p,e:=os.ReadFile(filepath.Join(dir,"data",x.File));mustOK(t,e)
  d:=sha256.Sum256(p)
  if hex.EncodeToString(d[:])!=x.Sha256{t.Fatal("wrong source range",x.File)}
  if chunks[x.Family]==nil{chunks[x.Family]=map[int][]byte{}}
  chunks[x.Family][x.Step]=append(chunks[x.Family][x.Step],p...)
 }
 real:=map[string][][]byte{}
 for family,days:=range chunks{
  var order []int
  for step:=range days{order=append(order,step)}
  slices.Sort(order)
  if len(order)!=3{t.Fatal("unexpected pinned trajectory",family)}
  for _,step:=range order{
   if len(days[step])!=3*(256<<10){t.Fatal("unexpected slice union",family,step)}
   real[family]=append(real[family],days[step])
  }
 }
 base,split:=df25Reloc(4094,1<<20)
 _,js0,js1:=df16History(4094,1<<20)
 r:=rand.New(rand.NewPCG(4094,1))
 rnd:=make([]byte,1<<20);for i:=range rnd{rnd[i]=byte(r.Uint32())}
 holdouts:=[]struct{name string;base,tgt []byte}{
  {"relocation",base,split},{"record-json",js0,js1},{"unrelated-bytes",base,rnd},
  {"olmo-three-tensor",real["olmo"][1],real["olmo"][2]},
  {"pythia-three-tensor",real["pythia"][1],real["pythia"][2]},
  {"smol-three-tensor",real["smol"][1],real["smol"][2]},
 }
 for _,x:=range holdouts{
  t.Run(x.name,func(t *testing.T){
   bases:=[][]byte{x.base}
   src:=df16Srcs(bases)
   ops:=df16Match(t,bases,x.tgt)
   sum:=sha256.Sum256(x.tgt)
   o:=xdEncOpts{span:256<<10,program:512<<10,resid:true,demote:true,coding:true}
   l:=0
   for _,op:=range ops{if op.base<0{l+=len(op.lit)}}
   var envelope []byte
   var refs []xdBaseRef
   var layout [][]xdOp
   n:=5
   if testRace{n=1}
   for round:=range n{
    for j:=range 4{
     m:=(round+j)%4
     ma4094Mode=m
     var a,b runtime.MemStats
     runtime.ReadMemStats(&a)
     started:=time.Now()
     out,rf,ly,e:=xdEncodeFramed(src,ops,x.tgt,sum,o.span,o.program,o)
     ns:=time.Since(started).Nanoseconds()
     runtime.ReadMemStats(&b)
     mustOK(t,e)
     if round==0&&j==0{envelope,refs,layout=out,rf,ly
     }else if !bytes.Equal(out,envelope)||!reflect.DeepEqual(refs,rf)||!reflect.DeepEqual(layout,ly){t.Fatal("frame semantics changed")}
     dec,e:=df16EngineDecode(out,bases)
     mustOK(t,e)
     if !bytes.Equal(dec,x.tgt){t.Fatal("changed decoded payload")}
     t.Logf("MA4094 %s round=%d mode=%d target=%d literals=%d ops=%d ns=%d alloc=%d calls=%d",x.name,round,m,len(x.tgt),l,len(ops),ns,b.TotalAlloc-a.TotalAlloc,b.Mallocs-a.Mallocs)
    }
   }
   t.Logf("MA4094 exact: %s",x.name)
  })
 }
}
