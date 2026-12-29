package main
import("bytes";"context";"fmt";"io";"os";"runtime";"testing";"time")
type countNARList3593 struct{f io.ReaderAt;n int64}
func(r *countNARList3593)ReadAt(p []byte,o int64)(int,error){n,e:=r.f.ReadAt(p,o);r.n+=int64(n);return n,e}
func TestListingScratch3593(t *testing.T){
 base:="/workspace/scratch/59970b1bf780/zs-nar3543/"
 for _,path:=range []string{"original.nar","holdout.nar","listing3588-fixtures/valid.nar","listing3588-fixtures/raw-name.nar"}{
  f,e:=os.Open(base+path);if e!=nil{t.Fatal(e)};st,e:=f.Stat();if e!=nil{t.Fatal(e)};r:=&countNARList3593{f:f};v,e:=OpenNAR(r,st.Size(),0,0);if e!=nil{t.Fatal(e)}
  var a,b bytes.Buffer;_,e1:=v.WriteNARListing(context.Background(),&a);_,e2:=v.WriteNARListingScratch3593(context.Background(),&b)
  if (e1==nil)!=(e2==nil)||!bytes.Equal(a.Bytes(),b.Bytes()){t.Fatal(path,e1,e2)}
  if e1!=nil{f.Close();continue}
  type row struct{Wall time.Duration;Alloc uint64;Reads int64}
  measure:=func(scratch bool)row{runtime.GC();var a,b runtime.MemStats;runtime.ReadMemStats(&a);r.n=0;start:=time.Now();var e error;if scratch{_,e=v.WriteNARListingScratch3593(context.Background(),io.Discard)}else{_,e=v.WriteNARListing(context.Background(),io.Discard)};if e!=nil{t.Fatal(e)};runtime.ReadMemStats(&b);return row{time.Since(start),b.TotalAlloc-a.TotalAlloc,r.n}}
  var old,new []row;for i:=0;i<5;i++{if i%2==0{old=append(old,measure(false));new=append(new,measure(true))}else{new=append(new,measure(true));old=append(old,measure(false))}}
  for i:=range old{if old[i].Reads!=new[i].Reads{t.Fatal("unexpected read change")}}
  fmt.Printf("actual %s nodes=%d bytes=%d old=%+v scratch=%+v\n",path,v.NodeCount(),a.Len(),old,new)
  f.Close()
 }
}
