package main
import(
 "archive/tar"
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "os"
 "runtime"
 "testing"
 "time"
)

func TestBacklogNativeRepRootMapHint2335(t *testing.T){
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 raw,e:=os.ReadFile("/tmp/zs-base231/zeros3.go");must(e)
 for _,members:=range []int{0,16,64,192}{
  t.Run(fmt.Sprint(members),func(t *testing.T){
   s,e:=OpenStore(t.TempDir());must(e);defer s.Close();must(s.CreateBucket("archive"))
   var data []byte
   if members==0{data,e=os.ReadFile("/tmp/zs-resume/studies/2229/layer.tar.gz");must(e)}else{
    var buf bytes.Buffer;tw:=tar.NewWriter(&buf);size:=max(384<<10,repDirectMax+1024)
    for i:=0;i<members;i++{at:=i*97313%(len(raw)-size);p:=raw[at:at+size];must(tw.WriteHeader(&tar.Header{Name:fmt.Sprintf("source-%04d.go",i),Size:int64(len(p)),Mode:0644,Format:tar.FormatUSTAR}));_,e=tw.Write(p);must(e)}
    must(tw.Close());data=buf.Bytes()
   }
   en,e:=s.PutObject("archive","input",data,"application/octet-stream",nil);must(e);m,e:=s.readVerifiedManifest(en.manifestUUID,en.manifestSHA256);must(e)
   root,floor,e:=s.repConstructAt(m,nil,nil,0,true);must(e)
   must(s.publishRepRootAt(root,floor))
   if members!=0&&len(root.Descs)<members/2{t.Fatal("actual virtual geometry too small",len(root.Descs))}
   frame,e:=root.marshal();must(e);p,e:=unmarshalRepRoot(frame);must(e);q,e:=p.marshal();must(e);old,e:=stockUnmarshalRepRoot2335(frame);must(e);ob,e:=old.marshal();must(e);if !bytes.Equal(frame,q)||!bytes.Equal(frame,ob){t.Fatal("exact canonical root bytes")}
   src:=s.newRepSource(p.Descs,nil);env:=&repEnv{Src:src,Limits:repProdLimits};n,h,e:=env.reconstruct(p.Rep,io.Discard);must(e);src.close();if n!=int64(len(data))||h!=sha256.Sum256(data){t.Fatal("exact native physical body")}
   for _,cut:=range []int{0,1,len(frame)/2,len(frame)-1}{a,ae:=stockUnmarshalRepRoot2335(frame[:cut]);b,be:=unmarshalRepRoot(frame[:cut]);if (ae==nil)!=(be==nil)||a!=nil||b!=nil{t.Fatal("ordinary truncated control",cut)}}
   for rep:=0;rep<3;rep++{for j:=0;j<2;j++{arm:=(rep+j)%2;runtime.GC();var before,after runtime.MemStats;runtime.ReadMemStats(&before);start:=time.Now();var last *repRoot
    for k:=0;k<128;k++{if arm==0{last,e=stockUnmarshalRepRoot2335(frame)}else{last,e=unmarshalRepRoot(frame)};must(e);if last.ObjSHA!=root.ObjSHA||len(last.Descs)!=len(root.Descs){t.Fatal("exact root parse")}}
    wall:=time.Since(start);runtime.ReadMemStats(&after);runtime.KeepAlive(last);t.Logf("members=%d desc=%d wire=%d arm=%d rep=%d calls=128 alloc=%d wall=%s",members,len(root.Descs),len(frame),arm,rep,after.TotalAlloc-before.TotalAlloc,wall)
   }}
   v,e:=s.Verify(true);must(e);if !v.OK(){t.Fatal(v.Issues)}
  })
 }
}
