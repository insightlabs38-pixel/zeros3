package main
import (
 "bytes"
 "crypto/sha256"
 "fmt"
 "os"
 "path/filepath"
 "testing"
 "time"
)
func TestMA4614Ext4RepairManifestGeometry(t *testing.T){
 top:=os.Getenv("MA4614_FS")
 if top==""{t.Fatal("missing workspace-backed scratch")}
 for _,shape:=range []struct{name string;refs int}{{"tiny",4},{"wide",128}}{
  t.Run(shape.name,func(t *testing.T){
   root,e:=os.MkdirTemp(top,"zs-manifest-geometry-");if e!=nil{t.Fatal(e)}
   defer os.RemoveAll(root)
   must:=func(e error){t.Helper();if e!=nil{t.Fatal(e)}}
   store,e:=OpenStore(root);must(e);defer store.Close()
   b,e:=store.newPackBuilder(tierHot,nil,1024);must(e);defer b.Abort()
   var physical,raw int64
   lookup:=map[[32]byte][]byte{}
   for i:=0;i<1024;i++{
    uuid:=fmt.Sprintf("%08x-0058-4ff0-9000-%012x",i+1,i+1)
    d:=fmt.Sprintf("%x",sha256.Sum256([]byte(uuid)))
    m:=manifestV1{ManifestFormatVersion:manifestFormatVersion,CDCFormatVersion:cdcFormatVersion,
     HashAlgorithm:"sha256",ManifestUUID:uuid,TotalLength:int64(shape.refs)*32768,
     ObjectSHA256:d,CreatedAt:time.Unix(1,0).UTC(),ContentType:"application/octet-stream",Chunks:make([]chunkRef,shape.refs)}
    for j:=range m.Chunks{
     id:=fmt.Sprintf("%x",sha256.Sum256([]byte(fmt.Sprintf("%s/%d",uuid,j))))
     m.Chunks[j]=chunkRef{SHA256:id,Length:32768}
    }
    body,e:=encodeBinaryManifest(m);must(e)
    path:=filepath.Join(root,"manifests",uuid+".json")
    must(writeFileDurable(filepath.Join(root,"tmp"),path,body))
    raw+=int64(len(body))
    physical+=allocatedBytes(path)
    sum:=sha256.Sum256(body)
    lookup[sum]=body
    b.addEncoded(sum,len(body),body,packCodecRaw)
   }
   must(syncDir(filepath.Join(root,"manifests")))
   path,entries,e:=b.Finish();must(e)
   f,e:=os.Open(path);must(e);defer f.Close();defer os.Remove(path)
   st,e:=f.Stat();must(e)
   parsed,_,e:=readPackLayout(f,st.Size());must(e)
   if len(entries)!=1024||len(parsed)!=len(entries){t.Fatal("native pack roster",len(entries),len(parsed))}
   for _,slot:=range parsed{
    want,ok:=lookup[slot.sha]
    have:=make([]byte,slot.stored)
    _,e=f.ReadAt(have,int64(slot.off));must(e)
    if !ok||slot.codec!=packCodecRaw||len(want)!=int(slot.logical)||!bytes.Equal(want,have)||sha256.Sum256(have)!=slot.sha{
     t.Fatal("changed record in physical packing",slot.off)
    }
    delete(lookup,slot.sha)
   }
   if len(lookup)!=0{t.Fatal("unpacked manifests",len(lookup))}
   packed:=allocatedBytes(path)
   t.Logf("MA4614 shape=%s manifests=1024 manifest_bytes=%d loose_blocks_bytes=%d packed_bytes=%d packed_blocks_bytes=%d peak_overlap_blocks_bytes=%d",shape.name,raw,physical,st.Size(),packed,physical+packed)
   if physical<raw||packed<st.Size()||packed>=physical{t.Fatal("fixture did not show allocation geometry",physical,packed)}
  })
 }
}
