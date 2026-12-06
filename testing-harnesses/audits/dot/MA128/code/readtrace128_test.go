package main
import("fmt";"testing")
var traceCalls128,traceBytes128 int64
func TestMA128StreamReads(t *testing.T){
 for _,c:=range cases128{
  f,_:=write128(t,c.n,c.w,c.kind)
  before,by:=traceCalls128,traceBytes128
  if _,_,e:=verifyPackFile(f);e!=nil{t.Fatal(e)}
  fmt.Printf("READ128\t%s\t%d\t%d\n",c.label,traceCalls128-before,traceBytes128-by)
 }
}
