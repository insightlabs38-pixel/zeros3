package main
import("archive/tar";"bytes";"compress/gzip";"crypto/sha256";"encoding/json";"fmt";"io";"os";"path/filepath";"testing";"time")
func source582(t *testing.T,v string,n int)[][]byte{
 f,e:=os.Open(filepath.Join(os.Getenv("ZEROS3_BACKLOG_582_TS"),v+".tgz"));if e!=nil{t.Fatal(e)};defer f.Close();g,e:=gzip.NewReader(f);if e!=nil{t.Fatal(e)};defer g.Close();r:=tar.NewReader(g);var out [][]byte
 for len(out)<n{h,e:=r.Next();if e==io.EOF{break};if e!=nil{t.Fatal(e)};if h.Typeflag!=tar.TypeReg&&h.Typeflag!=tar.TypeRegA{continue}
  for remaining:=h.Size;remaining>0&&len(out)<n;{size:=min(remaining,int64(4096));b:=make([]byte,size);if _,e=io.ReadFull(r,b);e!=nil{t.Fatal(e)};remaining-=size;if size>=1024{out=append(out,b)}}
 }
 if len(out)!=n{t.Fatal("actual source input",v,len(out))};return out
}
type hist582row struct{
 Key string `json:"key"`
 Version string `json:"version,omitempty"`
 ManifestUUID string `json:"manifest_uuid"`
 ManifestSHA [32]byte `json:"manifest_sha"`
 Size int64 `json:"size"`
 ETag string `json:"etag"`
 ContentType string `json:"content_type"`
 ArchivedAt time.Time `json:"archived_at,omitempty"`
 Reason string `json:"reason,omitempty"`
 Seq uint64 `json:"seq"`
 Current bool `json:"current,omitempty"`
}
func TestBacklogArchiveHistory582(t *testing.T){
 const keys=384
 sources:=[][][]byte{source582(t,"3.9.10",keys),source582(t,"4.0.8",keys),source582(t,"4.3.2",keys),source582(t,"4.3.3",keys)}
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 var snapshots []archiveRoot
 want:=map[[32]byte][]byte{}
 capture:=func(){entries,e:=s.captureSnapshotEntries("b","");if e!=nil{t.Fatal(e)};d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries};if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)};snapshots=append(snapshots,archiveRoot{Kind:"snapshot",ID:d.SnapshotID})}
 key:=func(i int)string{return fmt.Sprintf("source/%05d",i)}
 for round,bodies:=range sources{for i,b:=range bodies{if round==3&&i%10==0{continue};want[sha256.Sum256(b)]=b;done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(b),true,ingestOptions{size:int64(len(b)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b",key(i),ing,"application/octet-stream",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}}
  if round==2{for i:=0;i<keys;i+=5{if e=s.DeleteObject("b",key(i));e!=nil{t.Fatal(e)}}}
  capture()
 }
 native:=func(label string,roots []archiveRoot)(map[string]bool,map[[32]byte]bool,ArchiveStats){
  path:=filepath.Join(t.TempDir(),label+".tar");f,e:=os.Create(path);if e!=nil{t.Fatal(e)}
  st,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:archGzip,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
  vr,e:=verifyArchives([]string{path});if e!=nil||len(vr)!=1||vr[0].ID!=st.ID{t.Fatal("native archive verify",e)}
  manifests:=map[string]bool{};chunks:=map[[32]byte]bool{}
  for _,r:=range roots{d,e:=s.readSnapshot(r.ID);if e!=nil{t.Fatal(e)};for _,x:=range d.Entries{manifests[x.ManifestUUID]=true;sha,e:=decodeHexSHA256(x.ManifestSHA256);if e!=nil{t.Fatal(e)};_,m,e:=s.readBundleManifest(bundleManifestRef{x.ManifestUUID,sha});if e!=nil{t.Fatal(e)};for _,c:=range m.Chunks{sum,e:=decodeHexSHA256(c.SHA256);if e!=nil{t.Fatal(e)};chunks[sum]=true}}}
  t.Logf("actual_snapshot_archive scope=%s roots=%d manifests=%d chunks=%d archive_bytes=%d content_bytes=%d",label,len(roots),len(manifests),len(chunks),st.ArchiveBytes,st.StoredContent)
  return manifests,chunks,st
 }
 sparse,schunks,_:=native("first-last",[]archiveRoot{snapshots[0],snapshots[len(snapshots)-1]})
 full,fchunks,_:=native("every-phase",snapshots)
 var rows []hist582row;manifestBytes:=map[[32]byte]int64{};nodeBytes:=map[[32]byte]int64{};chunks:=map[[32]byte][]byte{};var sparseMiss,fullMiss,deleted,archived,current int
 add:=func(row hist582row){
  rows=append(rows,row);if !sparse[row.ManifestUUID]{sparseMiss++};if !full[row.ManifestUUID]{fullMiss++};if row.Current{current++}else{archived++;if row.Reason==historyReasonDeleted{deleted++}}
  var e error;var m manifestV1
  if row.Current{_,m,e=s.HeadObject("b",row.Key)}else{_,m,e=s.headReplicaVersion("b",row.Key,row.Version)}
  if e!=nil||m.TotalLength!=row.Size{t.Fatal("actual row lookup",e)}
  reader:=s.newAuthObjAt(m);served:=make([]byte,m.TotalLength);got,e:=reader.ReadAt(served,0);reader.close();if e!=nil||int64(got)!=m.TotalLength{t.Fatal("native version read",got,e)};original,ok:=want[sha256.Sum256(served)];if !ok||!bytes.Equal(served,original){t.Fatal("original version identity")}
  data,m,e:=s.readBundleManifest(bundleManifestRef{row.ManifestUUID,row.ManifestSHA});if e!=nil{t.Fatal(e)}
  data,nodes,e:=openListImage(data);if e!=nil{t.Fatal(e)};if _,ok:=manifestBytes[row.ManifestSHA];!ok{manifestBytes[row.ManifestSHA]=int64(len(data))}
  for _,n:=range nodes{nodeBytes[n.sum]=int64(len(n.data))}
  var h packHandles;defer h.close()
  for _,c:=range m.Chunks{sha,e:=decodeHexSHA256(c.SHA256);if e!=nil{t.Fatal(e)};if _,ok:=chunks[sha];ok{continue};done:=s.beginRead();raw,_,e:=s.casReadOrVirtualH(sha,&h);if e!=nil||int64(len(raw))!=c.Length||sha256.Sum256(raw)!=sha{done();t.Fatal("exact chunk",e)};chunks[sha]=bytes.Clone(raw);done()}
 }
 for i:=0;i<keys;i++{list,cur,e:=s.ListVersions("b",key(i));if e!=nil{t.Fatal(e)};for _,r:=range list{add(hist582row{Key:key(i),Version:r.versionID,ManifestUUID:r.manifestUUID,ManifestSHA:r.manifestSHA256,Size:r.size,ETag:r.etag,ContentType:r.contentType,ArchivedAt:r.archivedAt,Reason:r.reason,Seq:r.seq})};if cur!=nil{add(hist582row{Key:key(i),ManifestUUID:cur.manifestUUID,ManifestSHA:cur.manifestSHA256,Size:cur.size,ETag:cur.etag,ContentType:cur.contentType,Seq:cur.seq,Current:true})}}
 // Prospective independent descriptor reference; NOT a native archive or restore format.
 data,e:=json.Marshal(rows);if e!=nil{t.Fatal(e)};b:=encodeArchiveBlock(data,archGzip);decoded,e:=decodeArchiveBlock(&b.archiveRow,b.data);if e!=nil||!bytes.Equal(decoded,data){t.Fatal("exact descriptor coding",e)};var back []hist582row;if e=json.Unmarshal(decoded,&back);e!=nil{t.Fatal("history metadata decode",e)};again,e:=json.Marshal(back);if e!=nil||!bytes.Equal(again,data){t.Fatal("history metadata roundtrip",e)}
 var sparseExtra,fullExtra,totalChunks,manifestRaw,nodeRaw int64
 for sha,d:=range chunks{totalChunks+=int64(len(d));if !schunks[sha]{sparseExtra+=int64(len(d))};if !fchunks[sha]{fullExtra+=int64(len(d))}}
 for _,n:=range manifestBytes{manifestRaw+=n};for _,n:=range nodeBytes{nodeRaw+=n}
 t.Logf("history_ref keys=%d archived_versions=%d deleted_reason=%d current=%d rows=%d absent_first_last=%d absent_every_phase=%d unique_manifests=%d unique_chunks=%d raw_content=%d extra_raw_first_last=%d extra_raw_every_phase=%d raw_native_manifest_bytes=%d raw_native_node_bytes=%d proposed_descriptor_raw=%d proposed_descriptor_gzip=%d",keys,archived,deleted,current,len(rows),sparseMiss,fullMiss,len(manifestBytes),len(chunks),totalChunks,sparseExtra,fullExtra,manifestRaw,nodeRaw,len(data),b.stored)
 vr,e:=s.Verify(true);if e!=nil||!vr.OK(){t.Fatal("native deep store",e,vr.Issues)}
}
