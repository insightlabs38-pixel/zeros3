package main
import(
 "bytes"
 "context"
 "encoding/json"
 "fmt"
 "net/http"
 "os"
 "path/filepath"
 "testing"
)

func TestMA2522EquivalentDestOnly(t *testing.T){
 body,e:=os.ReadFile(filepath.Join(os.Getenv("MA2522_CORPUS"),"cmake-4.3.6.tar.gz"));mustOK(t,e)
 for _,skip:=range []bool{false,true}{
  t.Run(fmt.Sprint(skip),func(t *testing.T){
   p:=newDF86ReplPeers(t,12)
   p.cfg.IfUnchanged=skip
   var rows []nativeBatchObject
   bodies:=map[string][]byte{}
   goodMetadata:=map[string]string{"m":"yes","name":"テスト <>"}
   for i:=range 8{
    key:=fmt.Sprintf("objects/%02d",i)
    data:=body
    if i%2==1{data=genRandomBytes(int64(1100+i),24000)}
    bodies[key]=data
    _,e:=p.src.store.PutObject("source",key,data,"application/octet-stream",goodMetadata);mustOK(t,e)
    dst:=fmt.Sprintf("replica/%02d",i)
    if i<6{
     destBody:=data
     if i>=4{destBody=[]byte("old body")}
     metadata:=goodMetadata
     if i>=2 && i<4{metadata=map[string]string{"m":"not-the-same","name":"テスト <>"}}
     _,e=p.dst.store.PutObject("destination",dst,destBody,"application/octet-stream",metadata);mustOK(t,e)
    }
    rows=append(rows,nativeBatchObject{Bucket:"destination",Key:dst})
   }
   describe:=func(rows []nativeBatchObject)([]nativeBatchItem,int){
    req,e:=json.Marshal(nativeBatchEnvelope[nativeBatchObject]{Version:nativeBatchVersion,Items:rows});mustOK(t,e)
    res,blob,e:=p.cfg.Dest.signAndDoLimit(context.Background(),http.MethodPost,nativeBatchDescribe,req,map[string]string{"Content-Type":"application/json"},maxNativeBatchBytes);mustOK(t,e)
    if res.StatusCode!=200{t.Fatal(res.StatusCode)}
    var reply nativeBatchEnvelope[nativeBatchItem];mustOK(t,json.Unmarshal(blob,&reply))
    if len(reply.Items)!=len(rows){t.Fatal("describe size mismatch")}
    return reply.Items,len(blob)
   }
   full,fullWire:=describe(rows)
   for i:=range rows{rows[i].IdentityOnly,rows[i].CompareIdentity=!skip,skip}
   projected,projectWire:=describe(rows)
   for i,q:=range rows{
    if full[i].Status!=projected[i].Status {t.Fatal("status changed")}
    if full[i].Status!=200{continue}
    before,e:=nativeObjectDescription(full[i],q);mustOK(t,e)
    proposed,e:=nativeDestinationDescription(projected[i],q);mustOK(t,e)
    fallback,e:=nativeDestinationDescription(full[i],q);mustOK(t,e)
    if proposed.ETag!=before.ETag||fallback.ETag!=before.ETag{t.Fatal("precondition changed")}
    if skip{
     same,known:=descriptorIdentity(proposed).match(descriptorIdentity(before))
     if !same || !known {t.Fatal("equivalence inputs differ")}
    }
   }
   result,e:=replicateNamespace(p.cfg);mustOK(t,e)
   if !result.OK()||result.Replicated!=8||result.Stats.Unchanged!=btoi(skip)*2 {t.Fatalf("unexpected result: %+v",result)}
   df86CheckReplica(t,p.dst,bodies)
   for i:=range 8{
    key:=fmt.Sprintf("replica/%02d",i)
    history,cur,e:=p.dst.store.ListVersions("destination",key);mustOK(t,e)
    expected:=0
    if i<6&&(!skip||i>=2){expected=1}
    if cur==nil||len(history)!=expected{t.Fatalf("history changes for %s: %d expected %d",key,len(history),expected)}
    _,m,e:=p.dst.store.HeadObject("destination",key);mustOK(t,e)
    if !bytes.Equal([]byte(m.ContentType),[]byte("application/octet-stream"))||!equalMeta2522(m.Metadata,goodMetadata){t.Fatal("metadata not reproduced")}
   }
   t.Logf("MA2522 compare=%t full=%d projected=%d exact-copies=%d skipped=%d sent-payload=%d",skip,fullWire,projectWire,result.Replicated,result.Stats.Unchanged,result.Stats.UploadedBytes)
  })
 }
}
func equalMeta2522(rows []metadataKV,expected map[string]string)bool{
 if len(rows)!=len(expected){return false}
 for _,r:=range rows{if expected[r.Key]!=r.Value{return false}}
 return true
}
