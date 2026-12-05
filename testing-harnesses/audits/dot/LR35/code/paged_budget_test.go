package main
import(
 "bytes"
 "crypto/sha256"
 "testing"
)
func TestLR35PagedBudget(t *testing.T){
 b:=bytes.Repeat([]byte("anchor cache exact period"),1<<15)
 p:=dwDcoreDefaultParams()
 c:=&authIdxCache{budget:2<<20,m:make(map[[32]byte]*authIdxEnt)}
 sha:=sha256.Sum256(b)
 x,e:=c.get(sha,b,p)
 if e!=nil||len(x.pages)==0||x.pageUsed==0{t.Fatalf("missing sparse lane %v",e)}
 y,e:=c.get(sha,b,p)
 if e!=nil||x!=y||x.footprint()+int64(cap(b))>c.budget{t.Fatalf("memo footprint not credited f=%d b=%d err=%v",x.footprint(),c.budget,e)}
 if x.footprint()>=int64(x.tmask+1)*8{t.Fatalf("page directory eliminated saving %d",x.footprint())}
 z:=bytes.Clone(b);z[len(z)-1]^=1
 wide,e:=dwDcoreBuildIndex([][]byte{z},p)
 if e!=nil||len(wide.pages)!=0||len(wide.table)==0{t.Fatalf("insufficient periodic proof admitted a physical sparse map: %v",e)}
 t.Logf("LR35SPARSE virtual=%d pageused=%d budgeted=%d cache_hit=%t",x.tmask+1,x.pageUsed,x.footprint(),x==y)
}
