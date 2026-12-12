package main

import (
 "bytes"
 "encoding/binary"
 "math/rand/v2"
 "testing"
 "time"
)
func TestMA1968BundleScratchAcrossCodecs(t *testing.T){
 rng:=rand.New(rand.NewPCG(1968,1))
 original:=map[string][]byte{}
 for i,key:=range []string{"alpha","beta","gamma","delta","epsilon","zeta","eta","theta"}{
  if i%2==0{
   p:=make([]byte,17000+i*719)
   for j:=range p{p[j]=byte(rng.Uint32())}
   original[key]=p
  }else{
   var head [8]byte;binary.LittleEndian.PutUint64(head[:],uint64(i))
   original[key]=append(head[:],bytes.Repeat([]byte{63+byte(i)},18000+i*917)...)
  }
 }
 dir,id:=bundleFixture(t,original)
 path,s:=bundleExportT(t,dir,id,true)
 if s.RawRecords==0||s.CompressedRecords==0{t.Fatalf("expected mixed fixture: %+v",s)}
 dst:=t.TempDir()
 result,e:=importBundleFile(dst,path);if e!=nil{t.Fatal(e)}
 if result.SnapshotID!=id{t.Fatalf("wrong snapshot: %+v",result)}
 bundleRestoreCheck(t,dst,id,original)
 src,e:=OpenStore(dir);if e!=nil{t.Fatal(e)}
 defer src.Close()
 entries,e:=src.captureSnapshotEntries("b","");if e!=nil{t.Fatal(e)}
 next:=newUUIDv7()
 e=src.publishSnapshot(snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:next,CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries})
 if e!=nil{t.Fatal(e)}
 var data bytes.Buffer
 stats,e:=src.exportDeltaMode(id,next,&data,true,true)
 if e!=nil||stats.PayloadChunks!=0{t.Fatalf("zero-body delta: %+v %v",stats,e)}
 // Verify and import an honest same-content next snapshot through
 // the ordinary store, without consulting any forged record.
 dest,e:=OpenStore(dst);if e!=nil{t.Fatal(e)}
 if _,e=dest.importDeltaBundle(bytes.NewReader(data.Bytes()));e!=nil{dest.Close();t.Fatal(e)}
 dest.Close()
 bundleRestoreCheckTo(t,dst,next,"restored-next",original)
}
