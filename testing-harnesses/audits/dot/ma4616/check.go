package main
import(
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
type manifestGeometry4616 struct{bytes []byte;sha [32]byte;loose int64}
type packedGroup4616 struct{path string;physical,size int64;entries []packEntry}
func TestMA4616Ext4SurvivorGeometry(t *testing.T){
 parent:=os.Getenv("MA4614_FS")
 if parent==""{t.Fatal("missing workspace")}
 top,e:=os.MkdirTemp(parent,"zs-manifest-survivors-");if e!=nil{t.Fatal(e)}
 defer os.RemoveAll(top)
 must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
 s,e:=OpenStore(top);must(e);defer s.Close()
 records:=make([]manifestGeometry4616,1024)
 for i:=range records{
  id:=fmt.Sprintf("%08x-0058-4ff0-9000-%012x",i+1,i+1)
  h:=fmt.Sprintf("%x",sha256.Sum256([]byte(id)))
  m:=manifestV1{ManifestFormatVersion:manifestFormatVersion,CDCFormatVersion:cdcFormatVersion,HashAlgorithm:"sha256",
   ManifestUUID:id,TotalLength:4*32768,ObjectSHA256:h,ContentType:"application/octet-stream",CreatedAt:time.Unix(1,0).UTC(),
   Chunks:[]chunkRef{{h,32768},{h,32768},{h,32768},{h,32768}}}
  p,e:=encodeBinaryManifest(m);must(e)
  loose:=filepath.Join(top,"manifests",id+".json")
  must(writeFileDurable(filepath.Join(top,"tmp"),loose,p))
  records[i]=manifestGeometry4616{p,sha256.Sum256(p),allocatedBytes(loose)}
 }
 must(syncDir(filepath.Join(top,"manifests")))
 makePack:=func(recs []manifestGeometry4616)packedGroup4616{
  t.Helper();builder,e:=s.newPackBuilder(tierHot,nil,len(recs));must(e)
  defer builder.Abort()
  for _,r:=range recs{builder.addEncoded(r.sha,len(r.bytes),r.bytes,packCodecRaw)}
  p,list,e:=builder.Finish();must(e)
  t.Cleanup(func(){os.Remove(p)})
  st,e:=os.Stat(p);must(e)
  return packedGroup4616{p,allocatedBytes(p),st.Size(),list}
 }
 const group=64
 packs:=make([]packedGroup4616,len(records)/group)
 for i:=range packs{packs[i]=makePack(records[i*group:(i+1)*group])}
 verify:=func(p packedGroup4616,selected map[[32]byte][]byte)int{
  t.Helper()
  f,e:=os.Open(p.path);must(e);defer f.Close()
  n:=0
  for _,entry:=range p.entries{
   want,ok:=selected[entry.sha]
   if !ok{continue}
   x:=make([]byte,entry.stored);_,e=f.ReadAt(x,int64(entry.off));must(e)
   if entry.codec!=packCodecRaw||!bytes.Equal(x,want)||sha256.Sum256(x)!=entry.sha{
    t.Fatal("changed survivor digest",entry.off)
   }
   n++
  }
  return n
 }
 for _,shape:=range []struct{name string;keep func(i int)bool}{
  {"scattered16",func(i int)bool{return i%64==0}},{"clustered16",func(i int)bool{return i<16}},
  {"scattered256",func(i int)bool{return i%4==0}},{"clustered256",func(i int)bool{return i<256}},
 }{
  t.Run(shape.name,func(t *testing.T){
   live:=map[[32]byte][]byte{}
   var selected []manifestGeometry4616
   var loose,old,new,rewritten int64
   for i,r:=range records{if shape.keep(i){live[r.sha]=r.bytes;selected=append(selected,r);loose+=r.loose}}
   x,y:=0,0
   for _,p:=range packs{if n:=verify(p,live);n>0{x+=n;old+=p.physical}}
   for i:=0;i<len(selected);i+=group{
    p:=makePack(selected[i:min(i+group,len(selected))])
    y+=verify(p,live);new+=p.physical;rewritten+=p.size
   }
   if x!=len(live)||y!=len(live){t.Fatal("survivor verification",x,y,len(live))}
   t.Logf("MA4616 shape=%s live=%d loose=%d original_retained=%d dense_repacked=%d logical_write=%d overlap=%d",shape.name,len(live),loose,old,new,rewritten,old+new)
  })
 }
}
