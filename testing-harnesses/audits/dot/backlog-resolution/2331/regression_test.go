package main
import(
 "bytes"
 "fmt"
 "os"
 "runtime"
 "testing"
 "time"
)
type followIdentity2331 struct{id string;sha [32]byte}
func frozenFollowManifest2331(s *Store,bucket string,refs []FollowRef)([]byte,int,error){
 histories:=map[string]map[followIdentity2331]bool{}
 var out []byte;lookups:=0
 for _,r:=range refs{
  sum,e:=decodeHexSHA256(r.SHA256);if e!=nil||!validSnapshotUUID(r.ID){return nil,lookups,fmt.Errorf("%w: follow: manifest %q",errVolumeArgument,r.ID)}
  h,ok:=histories[r.Key]
  if !ok{
   h=map[followIdentity2331]bool{}
   s.mu.Lock()
   cur,e:=s.objFind(bucket,r.Key)
   if e==nil{if cur!=nil{h[followIdentity2331{cur.manifestUUID,cur.manifestSHA256}]=true};var rows []*historyVersionEntry;rows,e=s.histFind(bucket,r.Key);if e==nil{for _,x:=range rows{h[followIdentity2331{x.manifestUUID,x.manifestSHA256}]=true}}}
   s.mu.Unlock();lookups++;if e!=nil{return nil,lookups,e};histories[r.Key]=h
  }
  if !h[followIdentity2331{r.ID,sum}]{return nil,lookups,followErr(errFollowGone,"%s of %q",r.ID,r.Key)}
  ref:=bundleManifestRef{r.ID,sum};data,_,e:=s.readBundleManifest(ref);if e!=nil{return nil,lookups,followErr(errFollowGone,"%s of %q: %v",r.ID,r.Key,e)}
  if len(out)>0&&len(out)+len(data)>snapManifestBatch{break}
  out=appendSnapManifest(out,ref,data)
 }
 return out,lookups,nil
}
func TestBacklogFrozenFollowManifests2331(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 for _,keys:=range []int{1,64}{
  s,e:=OpenStore(t.TempDir());must(e);must(s.CreateBucket("history"));must(s.KeepVersions("history"))
  var refs []FollowRef
  for i:=0;i<1024;i++{
   at:=i*7937%(len(raw)-4096);p:=append(bytes.Clone(raw[at:at+4096]),[]byte(fmt.Sprintf("real history %d",i))...)
   key:=fmt.Sprintf("key-%03d",i%keys);en,e:=s.PutObject("history",key,p,"application/octet-stream",nil);must(e)
   refs=append(refs,FollowRef{Key:key,ID:en.manifestUUID,SHA256:fmt.Sprintf("%x",en.manifestSHA256)})
   if i!=255&&i!=1023{continue}
   var wanted []FollowRef
   for j:=0;j<=i;j++{wanted=append(wanted,refs[(j*97)%(i+1)])}
   wanted=append(wanted,wanted[:16]...)
   stock,e:=s.followManifests("history",wanted);must(e);if len(stock)==0{t.Fatal("actual native manifest batch")};served:=0;must(parseSnapManifests(stock,func(_ bundleManifestRef,_ []byte)error{served++;return nil}));if served!=len(wanted){t.Fatal("actual batch cut would invalidate counted baseline",served,len(wanted))}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();lookups:=0
    for k:=0;k<3;k++{var b []byte;if arm==0{b,e=s.followManifests("history",wanted);lookups+=len(wanted)}else{var n int;b,n,e=frozenFollowManifest2331(s,"history",wanted);lookups+=n};must(e);if !bytes.Equal(b,stock){t.Fatal("exact native batch bytes")}}
    wall:=time.Since(start);runtime.ReadMemStats(&after);t.Logf("actual_keys=%d actual_versions=%d refs=%d arm=%d rep=%d lookups=%d output=%d alloc=%d wall=%s",keys,i+1,len(wanted),arm,rep,lookups,len(stock),after.TotalAlloc-before.TotalAlloc,wall)
   }}
   wrong:=append([]FollowRef(nil),wanted[:4]...);wrong[2].ID=newUUIDv7()
   _,oe:=s.followManifests("history",wrong);_,_,ne:=frozenFollowManifest2331(s,"history",wrong);if oe==nil||ne==nil||oe.Error()!=ne.Error(){t.Fatal("ordinary missing-version exact refusal")}
  }
  v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)};must(s.Close())
 }
}
