package main

import (
 "bytes"
 "fmt"
 "testing"
 "time"
)
func TestMA162TimestampProjection(t *testing.T) {
 for _, n:=range []int{0,1,64,193,1025}{
  for _, offset:=range []int{0,-19800,20700}{
   want:=time.Date(2026,12,6,9,12,14,123456789,time.FixedZone("",offset))
   full:=manifestV1{ManifestFormatVersion:manifestFormatVersion,CDCFormatVersion:cdcFormatVersion,HashAlgorithm:"sha256",ManifestUUID:"fixture",VersionID:"v",CreatedAt:want,ContentType:"text/plain",ETag:"fixture", Metadata:[]metadataKV{{Key:"a",Value:"test"},{Key:"b",Value:"∆"}}}
   for i:=0;i<n;i++ { l:=int64(1+i%2048);full.Chunks=append(full.Chunks,chunkRef{SHA256:fmt.Sprintf("%064x",i+10),Length:l});full.TotalLength+=l }
   wire,e:=encodeBinaryManifest(full);if e!=nil{t.Fatal(e)}
   normal,e:=decodeBinaryManifest(wire);if e!=nil{t.Fatal(e)}
   projected,e:=decodeBinaryManifestFields162(wire,false);if e!=nil{t.Fatal(e)}
   if len(normal.Chunks)!=n||len(projected.Chunks)!=0||normal.TotalLength!=projected.TotalLength||!want.Equal(normal.CreatedAt)||!normal.CreatedAt.Equal(projected.CreatedAt)||iso8601(normal.CreatedAt)!=iso8601(projected.CreatedAt){t.Fatalf("projection changed manifest timestamps or validation at %d",n)}
   again,e:=encodeBinaryManifest(normal);if e!=nil||!bytes.Equal(again,wire){t.Fatal("ordinary materialization changed")}
  }
 }
}
