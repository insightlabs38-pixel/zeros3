package main
import(
 "crypto/sha256"
 "encoding/binary"
 "encoding/json"
 "fmt"
 "os"
 "runtime"
 "time"
)
const dim=784
func scalar(a,b []byte) uint32{var s uint32;for i,x:=range a{d:=int32(x)-int32(b[i]);s+=uint32(d*d)};return s}
func wideScalar(a,b []int32)uint32{var s uint32;for i,x:=range a{d:=x-b[i];s+=uint32(d*d)};return s}
func widen(p []byte)[]int32{q:=make([]int32,len(p));for i,x:=range p{q[i]=int32(x)};return q}
func main(){
 if len(os.Args)!=4{panic("source queries oracle")}
 a,e:=os.ReadFile(os.Args[1]);if e!=nil{panic(e)};q,e:=os.ReadFile(os.Args[2]);if e!=nil{panic(e)};o,e:=os.ReadFile(os.Args[3]);if e!=nil{panic(e)}
 var m map[string]any;if e=json.Unmarshal(o,&m);e!=nil{panic(e)}
 if len(a)!=10000*dim||len(q)!=25*dim||fmt.Sprintf("%x",sha256.Sum256(a))!=m["source_sha256"]||fmt.Sprintf("%x",sha256.Sum256(q))!=m["query_sha256"]{panic("actual fixture")}
 runtime.GC();var a0,a1 runtime.MemStats;runtime.ReadMemStats(&a0);start:=time.Now();aw,qw:=widen(a),widen(q);runtime.ReadMemStats(&a1)
 fmt.Printf("version=%s lanes=%d widened_bytes=%d widen_alloc=%d widen_wall=%s\n",runtime.Version(),lanes(),4*(len(aw)+len(qw)),a1.TotalAlloc-a0.TotalAlloc,time.Since(start))
 // Every actual coordinate and every partial tail is checked independently before timing.
 for n:=0;n<=dim;n++{x,y:=a[:n],q[:n];wx,wy:=aw[:n],qw[:n];want:=scalar(x,y);if wideScalar(wx,wy)!=want||wideSIMD(wx,wy)!=want||rawSIMD(x,y)!=want{panic(fmt.Sprint("distance tail ",n))}}
 fs:=[]string{"scalar-byte","scalar-wide","portable-wide","portable-raw"}
 for rep:=0;rep<3;rep++{for k:=range fs{arm:=(rep+k)%len(fs);runtime.GC();var m0,m1 runtime.MemStats;runtime.ReadMemStats(&m0);start:=time.Now()
  scores:=make([]byte,0,25*10000*4)
  for qi:=0;qi<25;qi++{qb:=q[qi*dim:(qi+1)*dim];qw0:=qw[qi*dim:(qi+1)*dim]
   for i:=0;i<10000;i++{ab:=a[i*dim:(i+1)*dim];av:=aw[i*dim:(i+1)*dim];var d uint32
    switch arm{case 0:d=scalar(ab,qb);case 1:d=wideScalar(av,qw0);case 2:d=wideSIMD(av,qw0);case 3:d=rawSIMD(ab,qb)}
    scores=binary.LittleEndian.AppendUint32(scores,d)
   }}
  elapsed:=time.Since(start);runtime.ReadMemStats(&m1);h:=fmt.Sprintf("%x",sha256.Sum256(scores));if h!=m["distance_sha256"]{panic("independent exact distances")}
  fmt.Printf("arm=%s rep=%d bytes=%d sha=%s alloc=%d wall=%s\n",fs[arm],rep,len(scores),h,m1.TotalAlloc-m0.TotalAlloc,elapsed)
 }}
}
