package main
import("fmt";"errors";"sync/atomic";"testing")
var opens129,layout129 atomic.Int64
func TestMA129ScanPaths(t *testing.T){
 for _,q:=range []struct{label,codec string; count,size int}{
  {"small","deflate",32,768},{"large-raw","raw",12,128<<10},{"blocked","blocked",16,64<<10},{"native","native",8,64<<10},
 }{
  name,_:=write128(t,q.count,q.size,q.codec)
  for _,mode:=range []string{"scrub","retain","reject"}{
   accept:=0
   o,i:=opens129.Load(),layout129.Load()
   var gate func(packInfo,[]packEntry)bool
   if mode!="scrub"{gate=func(_ packInfo,e []packEntry)bool{return mode!="reject"&&len(e)==q.count}}
   info,_,e:=verifyPackFileGate(name,gate,func(e packEntry,data,stored []byte)bool{
    if len(data)!=q.size||len(stored)!=int(e.stored){t.Fatal("callback mismatch")}
    accept++;return true
   },nil)
   expect:=q.count
   if mode=="reject"{expect=0;if !errors.Is(e,errPackNeedsRewrite){t.Fatal(mode,e)}}else if e!=nil{t.Fatal(mode,e)}
   if accept!=expect{t.Fatal(mode,accept,expect)}
   fmt.Printf("SCAN129\t%s\t%s\t%d\t%d\t%d\t%s\n",q.label,mode,opens129.Load()-o,layout129.Load()-i,accept,info.id)
  }
 }
}
func BenchmarkMA129(b *testing.B){
 for _,q:=range []struct{label,codec string;n,w int}{{"tiny","deflate",18,64},{"small","deflate",128,768},{"raw","raw",48,4096}}{
  for _,mode:=range []string{"scrub","retain","reject"}{
   b.Run(q.label+"/"+mode,func(b *testing.B){
    p,_:=write128(b,q.n,q.w,q.codec)
    var fn func(packInfo,[]packEntry)bool
    if mode!="scrub"{fn=func(_ packInfo,e []packEntry)bool{return mode=="retain"&&len(e)==q.n}}
    b.ReportAllocs();b.ResetTimer()
    for range b.N{
     if _,_,e:=verifyPackFileGate(p,fn,nil,nil);e!=nil&&mode!="reject"{b.Fatal(e)}
    }
   })
  }
 }
}
