package main
import (
 "fmt"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)
func TestMA2452RepresentationJobReportIdentity(t *testing.T){
 s:=repOpenStore(t,repModeShadow)
 for i:=range 6{
  b:=repTestSQLite(2450+i,4096,int64(i))
  _,e:=s.PutObject("b",fmt.Sprintf("r-%02d",i),b,"application/octet-stream",nil);mustOK(t,e)
 }
 for i:=range 20{
  _,e:=s.PutObject("b",fmt.Sprintf("raw-%02d",i),[]byte(fmt.Sprint("not a representation ",i)),"text/plain",nil);mustOK(t,e)
 }
 rr,e:=s.reachabilityScan(true,nil);mustOK(t,e)
 var stock,got VerifyResult
 s.ma2452StockDeepRepresentations(rr,&stock)
 s.verifyRepresentationsDeep(rr,&got)
 if stock.RepresentationsVerified!=6||!reflect.DeepEqual(stock,got){t.Fatalf("job set or result order differs (%d,%d)",stock.RepresentationsVerified,got.RepresentationsVerified)}
 // An ordinary unrelated file does not become a verification job.
 mustOK(t,os.WriteFile(filepath.Join(s.repRootsDir(),"unrelated.note"),[]byte("example"),0600))
 got=VerifyResult{}
 s.verifyRepresentationsDeep(rr,&got)
 if !reflect.DeepEqual(stock,got){t.Fatal("unrelated directory entry changed result")}
}
