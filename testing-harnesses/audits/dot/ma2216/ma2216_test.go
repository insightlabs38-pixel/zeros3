//go:build linux

package main

import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "io"
 "maps"
 "net/http"
 "net/http/httptest"
 "os"
 "os/exec"
 "path/filepath"
 "slices"
 "testing"
 "time"
)

func TestMA2216OffloadApplyByteIdentity(t *testing.T) {
 t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
 defer ma2215Mode.Store(0)
 defer func(){ma2215Trace=nil}()
 seed,bodies:=df22Store(t,12,1_100_000)
 pre,e:=OpenStore(seed);mustOK(t,e)
 entries,e:=pre.captureSnapshotEntries("b","");mustOK(t,e)
 desc:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries}
 mustOK(t,pre.publishSnapshot(desc));mustOK(t,pre.Close())
 var keys []string
 for key:=range bodies{keys=append(keys,key)}
 slices.Sort(keys)
 var base map[string][32]byte
 var groups []string
 for mode:=range 4 {
  r:=newDF22Remote(t)
  dst:=filepath.Join(t.TempDir(),"clone")
  if out,err:=exec.Command("cp","-a",seed,dst).CombinedOutput();err!=nil{t.Fatalf("clone: %v %s",err,out)}
  _=os.Remove(filepath.Join(dst,"LOCK"))
  mustOK(t,RemoteInit(dst,remoteConfig{Endpoint:r.url,Bucket:r.bucket,Region:"us-east-1"}))
  st,e:=OpenStore(dst);mustOK(t,e)
  opt:=DefaultRemoteOffloadOptions();opt.BundleBelow=3<<20;opt.BundleTarget=10<<20;opt.Apply=true
  ma2215Mode.Store(int32(mode));ma2215Trace=[]string{}
  rep,e:=st.remoteOffload(opt);mustOK(t,e)
  if rep.Packs<4||rep.VerifyBytes!=rep.ObjectBytes||rep.ObjectBytes==0{t.Fatal("real verified publication",mode,rep)}
  trace:=slices.Clone(ma2215Trace)
  st.Close()
  st,e=OpenStore(dst);mustOK(t,e)
  seal,e:=st.readSnapshot(desc.SnapshotID);mustOK(t,e)
  if len(seal.Entries)!=len(entries){t.Fatal("snapshot was not preserved",mode)}
  got:=make(map[string][32]byte)
  for _,p:=range st.packSnap().packs{
   if b:=remoteBodyAt(p.path);b!=nil {
    for _,fp:=range []string{p.path,filepath.Join(filepath.Dir(p.path),b.side.ID+remoteSidecarSuffix)}{
     x,e:=os.ReadFile(fp);mustOK(t,e)
     got[filepath.Base(fp)]=sha256.Sum256(x)
    }
   }
  }
  if len(got)!=2*rep.Packs{t.Fatal("expected all stub and sidecar blobs",mode,len(got),rep.Packs)}
  if mode==0{base,groups=got,trace}else if !maps.Equal(base,got)||!slices.Equal(groups,trace){t.Fatal("exact publication identity changed",mode)}
  svc,signer:=newTestServerAndSignerFor(t,st)
  srv:=httptest.NewServer(svc)
  for i,key:=range keys{
   want:=bodies[key]
   for j:=range 6{
    a:=i*739+j*11657
    h:=map[string]string{"Range":fmt.Sprintf("bytes=%d-%d",a,a+4095)}
    status:=http.StatusPartialContent
    data:=want[a:a+4096]
    if j==0{h=nil;status=http.StatusOK;data=want}
    resp:=doSignedRequest(t,srv.Client(),srv.URL,signer,http.MethodGet,"/b/"+key,nil,h)
    b,e:=io.ReadAll(resp.Body);resp.Body.Close()
    if e!=nil||resp.StatusCode!=status||!bytes.Equal(data,b){t.Fatal("exact signed published/reopened body",mode,key,j,e)}
   }
  }
  srv.Close();st.Close()
  t.Logf("MA2216 publish mode=%d packs=%d groups=%d hashed_files=%d signed=%d",mode,rep.Packs,len(trace),len(got),len(keys)*6)
 }
}
