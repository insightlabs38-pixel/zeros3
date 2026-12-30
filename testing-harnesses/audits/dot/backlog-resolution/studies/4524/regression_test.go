package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestHDF5ModernMixedWidth4524(t *testing.T){
 type rec struct{Coordinates []uint64;Offset,WireBytes int64;WireSHA string;Mask uint32}
 type row struct{File,FileSHA string;Userblock,OffsetSize int;IndexType byte;Chunks []rec}
 id:=func(s string)[32]byte{b,e:=hex.DecodeString(s);if e!=nil||len(b)!=32{t.Fatal("digest")};return [32]byte(b)}
 ctx:=context.Background();files,chunks:=0,0;var wire int64
 for _,s:=range []struct{ID,Env string}{{"4508","ZS4508_INPUT"},{"4511","ZS4511_INPUT"},{"4514","ZS4514_INPUT"},{"4522","ZS4522_INPUT"}}{var m struct{Rows []row};raw,e:=os.ReadFile("/tmp/zs-resume/studies/"+s.ID+"/out/result.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
 for _,q:=range m.Rows{b,e:=os.ReadFile(filepath.Join(os.Getenv(s.Env),q.File));if e!=nil{t.Fatal(e)};wh:=id(q.FileSHA);if sha256.Sum256(b)!=wh{t.Fatal("source")};r:=bytes.NewReader(b)
  d,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,1000,20000)
  if e!=nil{t.Fatal(q.File,e)};if d.IndexType!=q.IndexType||d.Physical.SourceBytes!=int64(len(b))||d.Physical.SourceSHA!=wh||d.Physical.RootGroup<int64(q.Userblock)||d.Physical.ObjectHeader<int64(q.Userblock)||len(d.Physical.Chunks)!=len(q.Chunks){t.Fatal("directory",q.File)}
  for i,c:=range q.Chunks{v:=d.Physical.Chunks[i];if hdf5LegacyCoordinatesCompare(v.Coordinates,c.Coordinates)!=0||v.Offset!=c.Offset||v.Bytes!=c.WireBytes||v.FilterMask!=c.Mask||v.SHA!=id(c.WireSHA){t.Fatal("physical receipt",q.File,i)};z,e:=ReadHDF5ModernChunkCoordinates(ctx,r,d,c.Coordinates,c.WireBytes);if e!=nil||!bytes.Equal(z,b[c.Offset:c.Offset+c.WireBytes]){t.Fatal("absolute selected read",q.File,i,e)};chunks++;wire+=c.WireBytes}
  if q.OffsetSize==4&&q.IndexType==3&&d.Pages>1{if p,e:=BuildHDF5ModernPhysicalDirectory(ctx,r,int64(len(b)),wh,"weather",int64(len(b)),1<<20,1<<20,100000,d.Pages-1,20000);e==nil||p!=nil{t.Fatal("page budget")}}
  files++
 }}
 if files!=57||chunks!=11080||wire!=1603502{t.Fatal("external file inventory",files,chunks,wire)};t.Logf("actual modern width4/width8 files=%d physical chunks=%d original bytes=%d",files,chunks,wire)
}
