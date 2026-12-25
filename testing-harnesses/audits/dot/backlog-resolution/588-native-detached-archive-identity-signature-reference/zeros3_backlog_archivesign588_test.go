package main
import("bytes";"crypto/ed25519";"crypto/rand";"crypto/sha256";"encoding/hex";"encoding/json";"fmt";"os";"path/filepath";"testing";"time")
type sig588 struct{Version int `json:"version"`;Algorithm string `json:"algorithm"`;ArchiveID string `json:"archive_id"`;KeyID string `json:"key_id"`;Signature []byte `json:"signature"`}
func message588(id string)([]byte,error){d,e:=hex.DecodeString(id);if e!=nil||len(d)!=32{return nil,fmt.Errorf("archive ID format")};return append([]byte("zeros3 portable archive signature v1\x00"),d...),nil}
func TestBacklogArchiveSign588(t *testing.T){
 s,e:=OpenStore(t.TempDir());if e!=nil{t.Fatal(e)};defer s.Close();if e=s.CreateBucket("b");e!=nil{t.Fatal(e)}
 source,e:=os.ReadFile(filepath.Join(os.Getenv("ZEROS3_BACKLOG_588_TS"),"2.0.10.tgz"));if e!=nil{t.Fatal(e)}
 done:=s.beginOp();ing,e:=s.ingestStream(bytes.NewReader(source),true,ingestOptions{size:int64(len(source)),overlapFlush:true});if e==nil{_,e=s.commitIngested("b","typescript-2.0.10.tgz",ing,"application/gzip",nil,putCondition{})};done();if e!=nil{t.Fatal(e)}
 entries,e:=s.captureSnapshotEntries("b","");if e!=nil||len(entries)!=1{t.Fatal(e)};d:=snapshotDescriptorV1{SnapshotFormatVersion:snapshotFormatVersion,SnapshotID:newUUIDv7(),CreatedAt:time.Now().UTC(),SourceBucket:"b",Entries:entries};if e=s.publishSnapshot(d);e!=nil{t.Fatal(e)}
 pub,priv,e:=ed25519.GenerateKey(rand.Reader);if e!=nil{t.Fatal(e)};kid:=sha256.Sum256(pub);roots:=[]archiveRoot{{Kind:"snapshot",ID:d.SnapshotID}}
 for _,codec:=range []uint8{archGzip,archLZMA}{
  name:=filepath.Join(t.TempDir(),fmt.Sprintf("archive-%d.tar",codec));f,e:=os.Create(name);if e!=nil{t.Fatal(e)}
  st,e:=writeArchive(s,nil,roots,f,archiveOptions{codec:codec,workers:1});if e!=nil{t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
  // Only sign an independently verified complete native archive identity.
  vr,e:=verifyArchives([]string{name});if e!=nil||len(vr)!=1||vr[0].ID!=st.ID{t.Fatal("native archive verify",e)}
  msg,e:=message588(st.ID);if e!=nil{t.Fatal(e)};start:=time.Now();sig:=ed25519.Sign(priv,msg);sign:=time.Since(start)
  det:=sig588{1,"Ed25519",st.ID,hex.EncodeToString(kid[:]),sig};encoded,e:=json.Marshal(det);if e!=nil{t.Fatal(e)}
  // The verifier receives the trusted public key separately, never from the detached receipt.
  var read sig588;if e=json.Unmarshal(encoded,&read);e!=nil{t.Fatal(e)}
  if read.Version!=1||read.Algorithm!="Ed25519"||read.ArchiveID!=vr[0].ID||read.KeyID!=hex.EncodeToString(kid[:]){t.Fatal("exact native identity receipt")}
  msg,e=message588(read.ArchiveID);if e!=nil{t.Fatal(e)};start=time.Now();if !ed25519.Verify(pub,msg,read.Signature){t.Fatal("valid signature")};vtime:=time.Since(start)
  t.Logf("native_archive_codec=%d bytes=%d exact_archive_id=%s detached_receipt_bytes=%d sign=%s verify=%s",codec,st.ArchiveBytes,st.ID,len(encoded),sign,vtime)
 }
 v,e:=s.Verify(true);if e!=nil||!v.OK(){t.Fatal("native deep",e,v.Issues)}
}
