package main

import (
 "bytes"
 "fmt"
 "math/rand/v2"
 "slices"
 "testing"
 "time"
)
func TestMA1976RepeatedBundleManifestVectors(t *testing.T){
 s,e:=OpenStore(t.TempDir())
 if e!=nil{t.Fatal(e)}
 defer s.Close()
 mustOK(t,s.CreateBucket("demo"))
 buf:=make([]byte,3<<20+99)
 r:=rand.New(rand.NewPCG(1976,4))
 for i:=range buf{buf[i]=byte(r.Uint32())}
 _,e=s.PutObject("demo","root-a",buf,"application/octet-stream",nil);mustOK(t,e)
 for i:=1<<20;i<(1<<20)+8192;i++{buf[i]^=77}
 _,e=s.PutObject("demo","root-b",buf,"application/octet-stream",nil);mustOK(t,e)
 for i:=range 132{
  key:="root-a";if i%2==1{key="root-b"}
  _,_,e:=s.CopyObject(CopyObjectRequest{SrcBucket:"demo",SrcKey:key,DstBucket:"demo",DstKey:fmt.Sprintf("copy-%05d",i)})
  mustOK(t,e)
 }
 entries,e:=s.captureSnapshotEntries("demo","");mustOK(t,e)
 if len(entries)!=134{t.Fatal("wrong valid copy fanout",len(entries))}
 id:=newUUIDv7()
 mustOK(t,s.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:id,CreatedAt:time.Unix(18000,0).UTC(),SourceBucket:"demo",Entries:entries}))
 plan,e:=s.planBundleSnapshot(id);mustOK(t,e)
 var all []bundleChunkDesc
 for _,r:=range plan.refs{
  _,m,e:=s.readBundleManifest(r);mustOK(t,e)
  all,e=appendManifestChunks(all,m);mustOK(t,e)
 }
 if len(all)!=int(plan.occurrences)||cap(plan.plan)*2>=len(all){t.Fatal("verified vector reuse did not preserve count while dropping duplicate scratch",len(all),cap(plan.plan),plan.occurrences)}
 want,e:=planBundleChunks(all);mustOK(t,e)
 if !slices.Equal(plan.plan,want){t.Fatal("verified dependency list changed")}
 var out bytes.Buffer
 st,e:=s.exportBundle(id,&out,true);mustOK(t,e)
 ex,e:=readBundle(bytes.NewReader(out.Bytes()),bundleSink{});mustOK(t,e)
 if st.ChunkOccurrences!=ex.ChunkOccurrences||st.UniqueChunks!=ex.UniqueChunks||st.BundleBytes!=ex.BundleBytes{t.Fatal("exact ordinary archive differs")}
}
