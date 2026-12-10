package main

import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "reflect"
 "runtime"
 "testing"
)

var lr418Sizes=struct{obj,member,index int64}{int64(reflect.TypeOf(repObject{}).Size()),int64(reflect.TypeOf(repMember{}).Size()),int64(reflect.TypeOf(repIndex{}).Size())}
func lr418Physical(r *repObject)int64{
 n:=lr418Sizes.obj+int64(cap(r.Recipe))+int64(cap(r.Members))*lr418Sizes.member+int64(cap(r.Indexes))*lr418Sizes.index
 for i:=range r.Members{n+=int64(cap(r.Members[i].Frame.Prefix))}
 return n
}
func lr418Heap(t *testing.T,raw []byte)int64{
 const copies=8
 held:=make([]*repObject,copies)
 var a,b runtime.MemStats
 runtime.GC();runtime.ReadMemStats(&a)
 for i:=range held{p,e:=unmarshalRep(raw,repProdLimits);mustOK(t,e);held[i]=p}
 runtime.GC();runtime.ReadMemStats(&b);runtime.KeepAlive(held)
 return max(0,(int64(b.HeapAlloc)-int64(a.HeapAlloc))/copies)
}
func TestLR418ParsedWrapperCharge(t *testing.T){
 l:=newAuthLab(t);l.s.rep.hardCodecs.Store(true)
 inputs:=[]struct{name string;b []byte}{}
 for _,f:=range []string{"ma863/data/wide_plain.parquet","ma863/data/wide_snappy.parquet","ma866/data/wide_snappy.sst","ma1095/fixture/v2-brotli.parquet","ma1080/fixtures/datapage_v2.snappy.parquet","ma808/inputs/libarchive.tar.gz"}{
  b,e:=os.ReadFile("../../"+f);mustOK(t,e)
  inputs=append(inputs,struct{name string;b []byte}{f,b})
 }
 inputs=append(inputs,struct{name string;b []byte}{"native-tar",gf2TarFixture(t,false)})
 for i,in:=range inputs{
  k:=fmt.Sprintf("obj%d",i);l.put(k,in.b)
  root,_,e:=l.s.repConstructAt(l.man(k),nil,nil,0,true)
  if e!=nil{t.Logf("excluded=%s reason=%v",in.name,e);continue}
  src:=l.s.newRepSource(root.Descs,nil)
  n,e:=src.Size(root.Rep);mustOK(t,e)
  raw:=make([]byte,n);mustOK(t,repReadFull(src,root.Rep,raw,0))
  if sha256.Sum256(raw)!=root.Rep{t.Fatal("fixture rep wrapper not verified")}
  obj,e:=unmarshalRep(raw,repProdLimits);mustOK(t,e)
  c,e:=(&repEnv{Src:src,Limits:repProdLimits}).open(root.Rep);mustOK(t,e)
  if !reflect.DeepEqual(c.Rep,obj){t.Fatal("native wrapper differs")}
  cap:=lr418Physical(obj)
  actual:=lr418Heap(t,raw)
  var pfx int
  for _,m:=range obj.Members{pfx+=len(m.Frame.Prefix)}
  var replay *bytes.Buffer
  if len(in.b)<=1<<20 {
   replay=&bytes.Buffer{}
   switch obj.Kind{
   case repKindParquet:_,e=repSCParquetRangeTo(c,replay,0,int64(len(in.b)));mustOK(t,e)
   case repKindSST:b,_,e:=repSCReadSSTRange(c,0,int64(len(in.b)));mustOK(t,e);replay.Write(b)
   }
   if replay.Len()>0&&!bytes.Equal(replay.Bytes(),in.b){t.Fatal("serving format scope differs")}
  }
  t.Logf("file=%s kind=%v wire=%d stock_charge=%d physical=%d heap=%d members=%d recipe=%d prefix=%d",in.name,obj.Kind,len(raw),4*len(raw)+256,cap,actual,len(obj.Members),len(obj.Recipe),pfx)
  src.close()
 }
 l.close()
}
