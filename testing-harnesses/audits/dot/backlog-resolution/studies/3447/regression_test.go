package main
import("crypto/sha256";"encoding/json";"fmt";"math/rand";"os";"slices";"testing";"time")
func TestBacklogNativeExFATBitmap3447(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 var ref struct{LogicalImage int64 `json:"logical_image"`;Size int64;First,Count uint32;Selected []struct{Offset int64;Length int;SHA string}}
 b,e:=os.ReadFile("/tmp/zs-resume/studies/3446/out/result.json");must(e);must(json.Unmarshal(b,&ref));if ref.LogicalImage!=8<<30||ref.Size!=6<<30||ref.Count!=1572864{t.Fatal("actual source reference")}
 p:="/workspace/scratch/59970b1bf780/zs-exfat3435/large3445.img";f,e:=os.Open(p);must(e);defer f.Close();st,e:=f.Stat();must(e);v,e:=OpenExFAT(f,st.Size(),0,0);must(e)
 stock:=func(rr []FATRun)error{for _,r:=range rr{for i:=uint32(0);i<r.Count;i++{if e:=v.allocated(r.First+i);e!=nil{return e}}};return nil}
 test:=func(first,count uint32){rr:=[]FATRun{{First:first,Count:count}};a,b:=stock(rr),v.checkRuns(rr);if (a==nil)!=(b==nil){t.Fatalf("bitmap decision differs first=%d count=%d stock=%v candidate=%v",first,count,a,b)}}
 for delta:=-16;delta<=16;delta++{for n:=uint32(1);n<=32;n++{test(uint32(int64(ref.First)+int64(delta)),n);test(uint32(int64(ref.First+ref.Count)+int64(delta)),n)}}
 rnd:=rand.New(rand.NewSource(3447));for i:=0;i<2048;i++{test(2+uint32(rnd.Int63n(int64(v.clusters)-64)),1+uint32(rnd.Intn(63)))}
 rr:=[]FATRun{{First:ref.First,Count:ref.Count}};var old,new []time.Duration
 for i:=0;i<7;i++{if i%2==0{a:=time.Now();must(stock(rr));old=append(old,time.Since(a));a=time.Now();must(v.checkRuns(rr));new=append(new,time.Since(a))}else{a:=time.Now();must(v.checkRuns(rr));new=append(new,time.Since(a));a=time.Now();must(stock(rr));old=append(old,time.Since(a))}}
 slices.Sort(old);slices.Sort(new);t.Logf("actual contiguous 6GiB, clusters=%d, per-cluster median=%s batched bitmap median=%s; old=%v new=%v",ref.Count,old[len(old)/2],new[len(new)/2],old,new)
 start:=time.Now();file,e:=v.OpenFile("/large.bin");must(e);if file.Info().Size!=ref.Size||len(file.Runs())!=1{t.Fatal("native real extent")};t.Logf("actual selected file open %s",time.Since(start))
 for _,r:=range ref.Selected{b:=make([]byte,r.Length);n,e:=file.ReadAt(b,r.Offset);must(e);if n!=len(b)||fmt.Sprintf("%x",sha256.Sum256(b))!=r.SHA{t.Fatal("actual selected bytes",r.Offset)}}
}
