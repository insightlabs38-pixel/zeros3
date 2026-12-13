package main
import(
 "encoding/json"
 "bytes"
 "os"
 "testing"
)
func TestMA2548CleanFixtureMembership(t *testing.T){
 p:=os.Getenv("MA2548_STORE")
 s,e:=OpenStore(p);mustOK(t,e);defer s.Close()
 v,e:=s.Verify(true);mustOK(t,e)
 if !v.OK()||v.CurrentRootCount!=120000{t.Fatalf("unexpected full verify: issues=%d roots=%d",len(v.Issues),v.CurrentRootCount)}
 a,e:=json.Marshal(v);mustOK(t,e)
 v,e=s.Verify(true);mustOK(t,e)
 b,e:=json.Marshal(v);mustOK(t,e)
 if !bytes.Equal(a,b){t.Fatal("clean verification not stable")}
}
func TestMA2548MaskBoundary(t *testing.T){
 if zero:=makeWholeProofInvalid(1048576,nil);len(zero)!=0||zero.has(1048575){t.Fatal("empty mask is not empty")}
 ids:=[]uint32{0,1,63,64,65,100,127,128,129}
 bits:=makeWholeProofInvalid(130,ids)
 expect:=make(map[int]bool)
 for _,id:=range ids{expect[int(id)]=true}
 for i:=0;i<130;i++{if bits.has(i)!=expect[i]{t.Fatal("membership differs",i)}}
}
