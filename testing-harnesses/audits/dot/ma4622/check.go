package main
import(
 "bytes"
 "encoding/binary"
 "fmt"
 "runtime"
 "strings"
 "testing"
 "time"
)
func TestMA4622RootWireBounds(t *testing.T){
 for _,storeWidth:=range []int{1,32,256}{
  h,ok:=rootWireSize4622(32,32,storeWidth,0);if !ok{t.Fatal("empty header")}
  n:=(remoteRootMaxBytes-h)/remoteRootEntryBytes
  if v,ok:=rootWireSize4622(32,32,storeWidth,n);!ok||v>remoteRootMaxBytes||v+remoteRootEntryBytes<=remoteRootMaxBytes{
   t.Fatal("last count within limit",storeWidth,n,v)
  }
  if _,ok:=rootWireSize4622(32,32,storeWidth,n+1);ok{t.Fatal("oversized count accepted",n+1)}
  for _,n:=range []int{0,16,8192,65536}{
   x:=&remoteRootManifest{Repository:strings.Repeat("a",32),Backup:"20261216-120000-0000000000000001",
    StoreID:strings.Repeat("b",storeWidth),InventoryBytes:16,Created:time.Unix(1,0).UTC(),Entries:make([]remoteRootEntry,n)}
   for i:=range x.Entries{
    e:=&x.Entries[i]
    binary.BigEndian.PutUint64(e.ID[24:],uint64(i+1))
    e.Kind,e.Size,e.SHA256=1,int64(i+1),e.ID
   }
   a,e:=x.encode();if e!=nil{t.Fatal(e)}
   b,e:=x.encodeExact4622();if e!=nil||!bytes.Equal(a,b)||cap(b)!=len(b){
    t.Fatal("wire proof or capacity",storeWidth,n,len(a),len(b),cap(b),e)
   }
   read,e:=decodeRemoteRootManifest(b);if e!=nil||len(read.Entries)!=n{t.Fatal("decoder interoperability",e)}
   for i,f:=range []func()([]byte,error){x.encode,x.encodeExact4622}{
    runtime.GC();var start,finish runtime.MemStats;runtime.ReadMemStats(&start)
    sum:=0;begin:=time.Now()
    for range 8{out,e:=f();if e!=nil{t.Fatal(e)};sum+=len(out)}
    dt:=time.Since(begin);runtime.ReadMemStats(&finish)
    if sum!=8*len(a){t.Fatal(fmt.Errorf("bad measured length %d",sum))}
    t.Logf("MA4622 store_id=%d entries=%d exact=%t wire=%d alloc_per=%d ns_per=%d",storeWidth,n,i==1,len(a),(finish.TotalAlloc-start.TotalAlloc)/8,dt.Nanoseconds()/8)
   }
  }
 }
}
