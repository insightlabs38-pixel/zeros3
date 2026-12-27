package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "testing"
 "time"
)
func TestBacklogActualThinClosure2322(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base227/zeros3.go");must(e)
 source,e:=OpenStore(t.TempDir());must(e);defer source.Close();must(source.CreateBucket("history"));must(source.KeepVersions("history"))
 var bodies [][]byte;var hashes [][32]byte
 p:=bytes.Clone(raw[:2<<20])
 for i:=0;i<4;i++{p=bytes.Clone(p);for at:=i*127;at<len(p);at+=16384{p[at]^=byte(i+1)};_,e=source.PutObject("history","body",p,"application/octet-stream",nil);must(e);bodies=append(bodies,p);hashes=append(hashes,sha256.Sum256(p))}
 report,e:=source.AuthorityMigrate(AuthPolicy{Bucket:"history",Prefix:"body",Apply:true,AllowDelta:true,MinSaving:.001,MinObject:32768,MaxDepth:3,MaxBases:1,Candidates:4,Workers:2,Order:"oldest"});must(e)
 target:=[32]byte{};var chain []*authRecord;which:=-1
 for i,h:=range hashes{r,e:=source.authLoad(h);must(e);if r==nil||r.Form!=authFormDelta{continue};c,e:=source.authClosureOrder(h,nil);must(e);if len(c)>len(chain){target=h;chain=c;which=i}}
 if len(chain)<2{t.Fatalf("actual native delta chain not achieved: %+v",report)}
 want:=bodies[which]
 var full bytes.Buffer;start:=time.Now();must(source.ExportAuthorityClosure(target,&full));fullTime:=time.Since(start)
 base:=chain[len(chain)-2];var baseFrame bytes.Buffer;must(source.ExportAuthorityClosure(base.SHA,&baseFrame))
 warm,e:=OpenStore(t.TempDir());must(e);defer warm.Close();must(warm.ImportAuthorityClosure(bytes.NewReader(baseFrame.Bytes())))
 verifyBody:=func(s *Store,id [32]byte,want []byte){
  c:=s.newAuthCtx();defer c.close();b,_,e:=c.body(id,0,1);must(e);got:=make([]byte,len(want));n,e:=b.ReadAt(got,0);if n!=len(got)||e!=nil&&e!=io.EOF||!bytes.Equal(got,want){t.Fatal("actual exact imported body",id,n,e)}
 }
 for i,h:=range hashes{if h==base.SHA{verifyBody(warm,h,bodies[i])}}
 destHas:=func(h [32]byte)bool{r,e:=warm.authLoad(h);must(e);return r!=nil}
 var thin bytes.Buffer;start=time.Now();must(source.ExportAuthorityClosureThin(target,destHas,&thin));thinTime:=time.Since(start)
 if thin.Len()>=full.Len(){t.Fatal("actual thin geometry not reduced",thin.Len(),full.Len())}
 before:=warm.allocatedBytes();start=time.Now();must(warm.ImportAuthorityClosure(bytes.NewReader(thin.Bytes())));warmTime:=time.Since(start);after:=warm.allocatedBytes();verifyBody(warm,target,want)
 cold,e:=OpenStore(t.TempDir());must(e);defer cold.Close()
 if e=cold.ImportAuthorityClosure(bytes.NewReader(thin.Bytes()));e==nil{t.Fatal("ordinary missing-base thin refusal absent")}
 if r,e:=cold.authLoad(target);e==nil&&r!=nil{t.Fatal("failed thin target committed")}
 preFull:=cold.allocatedBytes();start=time.Now();must(cold.ImportAuthorityClosure(bytes.NewReader(full.Bytes())));coldTime:=time.Since(start);postFull:=cold.allocatedBytes();verifyBody(cold,target,want)
 // Legacy negotiated refusal is before any transfer bytes; ordinary exact PUT is
 // the test's explicit fallback, not an HTTP replication integration assertion.
 var unsupported bytes.Buffer
 limited:=AuthCaps{Version:authXferVersion,StoreFormat:storeFormatVersionAuthority,MaxDepth:3,Forms:[]string{"pin"}}
 if e=source.ExportAuthorityClosureFor(target,limited,nil,&unsupported);e==nil||unsupported.Len()!=0{t.Fatal("incompatible native negotiation",e,unsupported.Len())}
 legacy,e:=OpenStore(t.TempDir());must(e);defer legacy.Close();must(legacy.CreateBucket("legacy"));_,e=legacy.PutObject("legacy","body",want,"application/octet-stream",nil);must(e)
 _,got,e:=legacy.GetObject("legacy","body");must(e);if sha256.Sum256(got)!=target{t.Fatal("ordinary fallback exact")}
 for _,s:=range []*Store{source,warm,cold,legacy}{v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}}
 t.Logf("actual chain=%d target_depth=%d full_wire=%d base_wire=%d thin_wire=%d full_export=%s thin_export=%s warm_delta_alloc=%d warm_import=%s cold_retry_delta_alloc=%d cold_import=%s ordinary_fallback=%d",len(chain),chain[len(chain)-1].Depth,full.Len(),baseFrame.Len(),thin.Len(),fullTime,thinTime,after-before,warmTime,postFull-preFull,coldTime,len(want))
}
