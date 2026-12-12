package main
import(
 "crypto/sha256"
 "encoding/hex"
 "os"
 "path/filepath"
 "testing"
)
func TestMA1737NativeReadIndexEvictionOrder(t *testing.T){
 s,e:=OpenStore(t.TempDir());mustOK(t,e);defer s.Close()
 p,e:=s.newPackBuilder(tierHot,nil,1);mustOK(t,e)
 data:=make([]byte,65536)
 p.Add(sha256.Sum256(data),data)
 stage,entries,e:=p.Finish();mustOK(t,e)
 info,e:=s.publishPack(tierHot,stage,entries);mustOK(t,e)
 f,e:=openPack(info.path);mustOK(t,e)
 raw,e:=buildRemoteReadIndex(f,info.size,info.id,0);mustOK(t,e);mustOK(t,f.Close())
 if len(raw)==0{t.Fatal("record has no index")}
 parsed,e:=parseRemoteReadIndex(raw);mustOK(t,e)
 // Independent cache fixture; the existing remote stub reader only uses the encoded
 // range index field in these temporary local files. No remote requests.
 c:=&remoteReadIndexes
 c.Lock()
 savedM,savedU:=c.m,c.used
 var savedKeys []remoteReadIndexKey
 for el:=c.order.Front();el!=nil;el=el.Next(){savedKeys=append(savedKeys,el.Value.(*remoteReadCacheItem).key)}
 c.reset()
 c.Unlock()
 defer func(){
  c.Lock();defer c.Unlock()
  c.reset();c.used=savedU
  for _,k:=range savedKeys{
   c.m[k]=c.order.PushBack(savedM[k].Value.(*remoteReadCacheItem))
  }
 }()
 old:=remoteReadIndexCacheBytes;remoteReadIndexCacheBytes=2*parsed.bytes
 defer func(){remoteReadIndexCacheBytes=old}()
 sha:=sha256.Sum256(raw);hexsha:=hex.EncodeToString(sha[:])
 owner:=&remoteBody{side:remoteSidecar{ReadIndexBytes:int64(len(raw)),ReadIndexSHA256:hexsha}}
 var paths [3]string
 for i:=range paths{
  paths[i]=filepath.Join(t.TempDir(),string(rune('a'+i))+".stub")
  mustOK(t,os.WriteFile(paths[i],append(make([]byte,packHeaderSize),raw...),0600))
 }
 a,b:=owner.readIndex(paths[0]),owner.readIndex(paths[1])
 if a==nil||b==nil||owner.readIndex(paths[0])!=a{t.Fatal("expected stable first entry")}
 if owner.readIndex(paths[2])==nil{t.Fatal("third native lookup failed")}
 c.Lock()
 n,m:=len(c.m),c.used
 gone:=c.m[remoteReadIndexKey{paths[1],hexsha}]==nil
 c.Unlock()
 if n!=2||m!=2*parsed.bytes||!gone{t.Fatalf("LRU order/charge changed: %d, %d, evicted=%v",n,m,gone)}
}
