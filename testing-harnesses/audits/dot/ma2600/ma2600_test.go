package main
import (
 "bytes"
 "net/http"
 "reflect"
 "testing"
)
func TestMA2600NativeDestinationProjection(t *testing.T){
 p:=newDF86Peer(t,"b");cfg:=p.cfg()
 block:=genRandomBytes(260000,1<<20)
 _,e:=p.srv.store.PutObject("b","a-large",bytes.Repeat(block,65),"application/octet-stream",map[string]string{"study":"descriptor"});mustOK(t,e)
 _,e=p.srv.store.PutObject("b","z-control",block,"application/octet-stream",nil);mustOK(t,e)
 a:=nativeBatchObject{Bucket:"b",Key:"a-large"};z:=nativeBatchObject{Bucket:"b",Key:"z-control"}
 miss:=nativeBatchObject{Bucket:"b",Key:"missing"}
 stock,e:=nativeBatchItems(cfg,nativeBatchDescribe,[]nativeBatchObject{a,z,miss});mustOK(t,e)
 aProject:=a;aProject.IdentityOnly=true;miss.IdentityOnly=true
 reduced,e:=nativeBatchItems(cfg,nativeBatchDescribe,[]nativeBatchObject{aProject,z,miss});mustOK(t,e)
 if len(stock)!=3||len(reduced)!=3||len(reduced[0].Body)>=len(stock[0].Body)||len(stock[0].Body)<10000||
  !bytes.Equal(stock[1].Body,reduced[1].Body)||stock[2].Status!=http.StatusNotFound||reduced[2].Status!=http.StatusNotFound{
  t.Fatal("mixed signed batch lost a full response or missing status",len(stock),len(reduced))
 }
 full,e:=nativeObjectDescription(stock[0],a);mustOK(t,e)
 projected,e:=nativeObjectDescription(reduced[0],aProject);mustOK(t,e)
 legacy,e:=nativeObjectDescription(stock[0],aProject);mustOK(t,e)
 if !reflect.DeepEqual(legacy,full)||len(full.Chunks)==0||!projected.NativeIdentityOnly||projected.Chunks!=nil{t.Fatal("projection and fallback were not exercised")}
 if _,e:=nativeObjectDescription(reduced[0],a);e==nil{t.Fatal("full consumer accepted a projected response")}
 t.Logf("MA2600 bytes=%d refs=%d response_full=%d response_projected=%d",full.Size,len(full.Chunks),len(stock[0].Body),len(reduced[0].Body))
 full.Chunks=nil;full.NativeIdentityOnly=true
 if !reflect.DeepEqual(full,projected){t.Fatal("identity, metadata or version differs")}
}
