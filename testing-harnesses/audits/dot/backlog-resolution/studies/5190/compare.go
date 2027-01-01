package main
import("bytes";"crypto/sha256";"encoding/binary";"encoding/json";"fmt";"os";"path/filepath";"runtime";"syscall";"time")
func fail(s string){panic(s)}
func cpu()int64{var r syscall.Rusage;if e:=syscall.Getrusage(syscall.RUSAGE_SELF,&r);e!=nil{panic(e)};return (r.Utime.Sec+r.Stime.Sec)*1000000+r.Utime.Usec+r.Stime.Usec}
func main(){
 dir:=os.Args[1]; raw,e:=os.ReadFile(filepath.Join(dir,"receipt.json"));if e!=nil{panic(e)}
 var sh []stockheader;var rh []reuseheader;stockmust(json.Unmarshal(raw,&sh));reusemust(json.Unmarshal(raw,&rh))
 var s []stockreceipt; var r []reusereceipt;for i:=range sh{s=append(s,stockload(dir,sh[i]));r=append(r,reuseload(dir,rh[i]))}
 // Exact wire for finite prefixes, not just decoded output size.
 var keys [][32]byte;for i:=0;i<5;i++{keys=append(keys,sha256.Sum256(binary.BigEndian.AppendUint32([]byte("ZeroS3 reference session"),uint32(i))))}
 for _,k:=range keys{for j:=range s{a:=stocknewEnc(k[:],s[j].set,1024);b:=reusenewEnc(reusenewKeyedHash(k[:]),r[j].set,1024);for i:=uint64(0);i<1024;i++{x:=stockwire(a.next(),uint64(len(s[j].set)),i);y:=reusewire(b.next(),uint64(len(r[j].set)),i);if !bytes.Equal(x,y){fail("wire differs")}}}}
 fmt.Println(`{"exact_finite_symbols":10240}`)
 var expected [2][5]stockresult
 for j:=range s{for i,k:=range keys{v:=stockreconcile(s[1-j],s[j],k[:],-1);if !v.Exact{fail("stock baseline")};expected[j][i]=v};k:=[]byte("local verification control");sd:=s[j];sd.tail=bytes.Clone(sd.tail);sd.tail[0]^=1;rd:=r[j];rd.tail=bytes.Clone(rd.tail);rd.tail[0]^=1;sc:=s[j];sc.h.Count++;rc:=r[j];rc.h.Count++;if stockreconcile(s[1-j],s[j],k,0).Exact||reusereconcile(r[1-j],r[j],k,0).Exact||stockreconcile(s[1-j],sd,k,-1).Exact||reusereconcile(r[1-j],rd,k,-1).Exact||stockreconcile(s[1-j],sc,k,-1).Exact||reusereconcile(r[1-j],rc,k,-1).Exact{fail("refusal")}}
 fmt.Println(`{"both_arms_exact_baseline":10,"both_arms_refusals":12}`)
 for rep:=0;rep<5;rep++{for arm:=0;arm<2;arm++{mode:=(arm+rep)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);c:=cpu();t:=time.Now();for j:=range s{for i,k:=range keys{want:=expected[j][i];if mode==0{if v:=stockreconcile(s[1-j],s[j],k[:],-1);v!=want{fail("stock changed")}}else{v:=reusereconcile(r[1-j],r[j],k[:],-1);if !v.Exact||v.Cells!=want.Cells||v.Wire!=want.Wire{fail("reuse changed")}}}};wall:=time.Since(t);ct:=cpu()-c;runtime.ReadMemStats(&after);fmt.Printf("{\"rep\":%d,\"reuse\":%t,\"cpu_us\":%d,\"wall_us\":%d,\"alloc_bytes\":%d,\"mallocs\":%d}\n",rep,mode==1,ct,wall.Microseconds(),after.TotalAlloc-before.TotalAlloc,after.Mallocs-before.Mallocs)}}
}
