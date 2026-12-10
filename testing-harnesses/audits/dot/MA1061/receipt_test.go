package main
import("testing";"bytes";"os";"encoding/binary";"encoding/json";"crypto/sha256";"fmt";"context";"sync/atomic";"runtime";"sort";"time")

var ma1061Mode,ma1061CountRuns,ma1061NativeWrites,ma1061Reused atomic.Int64
type ma1061Capture struct{chunks [][]byte;n,limit int64;overflow bool}
func (s *ma1061Capture) Write(p []byte)(int,error) {
 n:=len(p)
 if s.overflow{return n,nil}
 if int64(n)>s.limit-s.n {s.chunks=nil;s.overflow=true;return n,nil}
 s.n+=int64(n)
 for len(p)>0 {
  if len(s.chunks)==0||len(s.chunks[len(s.chunks)-1])==cap(s.chunks[len(s.chunks)-1]) {
   allocated:=int64(len(s.chunks))*(256<<10)
   s.chunks=append(s.chunks,make([]byte,0,min(256<<10,s.limit-allocated)))
  }
  i:=len(s.chunks)-1;b:=s.chunks[i]
  k:=min(cap(b)-len(b),len(p))
  s.chunks[i]=append(b,p[:k]...);p=p[k:]
 }
 return n,nil
}
func TestMA1061CaptureBounds(t *testing.T) {
 for _,n:=range []int{0,17,256<<10,256<<10+701} {
  s:=ma1061Capture{limit:int64(n)}
  if n>0 {
   want:=make([]byte,n);for i:=range want{want[i]=byte(i)}
   for at:=0;at<n;{
    k:=min(n-at,17117);s.Write(want[at:at+k]);at+=k
   }
   if s.overflow||!bytes.Equal(bytes.Join(s.chunks,nil),want){t.Fatal("capture differs")}
   var capSum int;for _,p:=range s.chunks{capSum+=cap(p)}
   if capSum>n{t.Fatal("capture exceeded cap")}
  }
  s.Write([]byte{1});if !s.overflow||s.chunks!=nil{t.Fatal("record must stay dropped when over cap")}
 }
}
type ma1061ST struct {
 DType string `json:"dtype"`
 Shape []int `json:"shape"`
 Off [2]int `json:"data_offsets"`
}
func ma1061Subset(t *testing.T,step,rows int)[]byte {
 t.Helper()
 f,e:=os.ReadFile(fmt.Sprintf("../../lr403/fixtures/step%d.safetensors",step));if e!=nil{t.Fatal(e)}
 n:=int(binary.LittleEndian.Uint64(f[:8]));var old map[string]ma1061ST
 if e=json.Unmarshal(f[8:8+n],&old);e!=nil{t.Fatal(e)}
 var keys []string
 for k,v:=range old {if v.DType=="F16"&&len(v.Shape)==2{keys=append(keys,k)}}
 sort.Strings(keys)
 dir:=make(map[string]ma1061ST)
 var body []byte
 for _,k:=range keys {
  v:=old[k];nbytes:=v.Off[1]-v.Off[0]
  if v.Shape[0]>rows {v.Shape[0]=rows;nbytes=2*rows*v.Shape[1]}
  if nbytes+len(body)>6<<20 {continue}
  at:=8+n+v.Off[0]
  if at<8+n||at+nbytes>len(f){t.Fatal("unsafe fixture bounds")}
  v.Off=[2]int{len(body),len(body)+nbytes};dir[k]=v
  body=append(body,f[at:at+nbytes]...)
 }
 h,e:=json.Marshal(dir);if e!=nil{t.Fatal(e)}
 for len(h)%8!=0{h=append(h,' ')}
 blob:=binary.LittleEndian.AppendUint64(nil,uint64(len(h)));blob=append(blob,h...);return append(blob,body...)
}
func TestMA1061PackedNumericApply(t *testing.T) {
 for _,s:=range []int{1024,6144} {
  a,b:=ma1061Subset(t,100000,s),ma1061Subset(t,101000,s)
  var want [32]byte
  for round:=range 3 {
   for _,mode:=range [][]int64{{0,8<<20,512<<10,0},{8<<20,0,0,512<<10},{0,512<<10,8<<20,0}}[round] {
    ma1061Mode.Store(mode);for _,p:=range []*atomic.Int64{&ma1061CountRuns,&ma1061NativeWrites,&ma1061Reused}{p.Store(0)}
    l:=newAuthLab(t);l.s.writeBinaryManifests=true;l.put("base",a);l.put("target",b)
    var m,n runtime.MemStats;runtime.ReadMemStats(&m);at:=time.Now()
    rep:=l.migrate(AuthPolicy{Order:"oldest",MinSaving:.01,MaxDepth:2,Workers:2,MaxReadAmp:-1})
    dt:=time.Since(at);runtime.ReadMemStats(&n)
    zn:=0
    for _,p:=range rep.Plans{if p.Reason=="zn7"{zn++}}
    if zn==0{t.Fatalf("fixture did not publish ZN7, plans=%+v",rep.Plans)}
    r,e:=l.s.authLoad(sha256.Sum256(b));if e!=nil||r==nil{t.Fatal("root not materialized",e)}
    blob,e:=l.s.authRecordBlob(r);if e!=nil{t.Fatal(e)}
    id:=sha256.Sum256(blob);if want==([32]byte{}){want=id};if id!=want{t.Fatal("native serialized root changed")}
    if _,e:=l.s.finishAuthorityArchive(context.Background(),0);e!=nil{t.Fatal(e)}
    l.close();l.open();read:=gf2SignedReader(t,l)
    if !bytes.Equal(read("target",0,0),b)||!bytes.Equal(read("target",10987,4096),b[10987:10987+4096]){t.Fatal("signed object or range differs")}
    t.Logf("MA1061 rows=%d r=%d limit=%d sizing=%d writes=%d reused=%d alloc=%d time=%d len=%d hash=%x",s,round,mode,ma1061CountRuns.Load(),ma1061NativeWrites.Load(),ma1061Reused.Load(),n.TotalAlloc-m.TotalAlloc,dt.Nanoseconds(),len(blob),id)
    l.close();if e=os.RemoveAll(l.dir);e!=nil{t.Fatal(e)}
   }
  }
 }
}
