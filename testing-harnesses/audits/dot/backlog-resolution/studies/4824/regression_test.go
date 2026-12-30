package main
import("bytes";"context";"crypto/sha256";"encoding/hex";"encoding/json";"os";"path/filepath";"testing")
func TestPostgresControlReceipt4824(t *testing.T){
 var m []struct{Stage,SourceSHA string;SourceBytes int64;System,Checkpoint,Redo,NextXID uint64;Version,Catalog,State,Timeline,PrevTimeline,NextOID,Align,Block,Relseg,WALBlock,WALSeg,Toast,Checksums,CRC uint32}
 p,e:=os.ReadFile("/tmp/zs-resume/studies/4823/out/reference.json");if e!=nil{t.Fatal(e)};if e=json.Unmarshal(p,&m);e!=nil{t.Fatal(e)}
 for _,a:=range m{p,e:=os.ReadFile(filepath.Join(os.Getenv("ZS4822_ROOT"),a.Stage,"control.bin"));if e!=nil{t.Fatal(e)};h:=sha256.Sum256(p);if hex.EncodeToString(h[:])!=a.SourceSHA{t.Fatal("original source")};d,e:=ReadPostgresControlReceipt(context.Background(),bytes.NewReader(p),a.SourceBytes,h,a.SourceBytes);if e!=nil{t.Fatal(a.Stage,e)};want:=PostgresControlReceipt{SourceSHA:h,System:a.System,Checkpoint:a.Checkpoint,Redo:a.Redo,NextXID:a.NextXID,Version:a.Version,Catalog:a.Catalog,State:a.State,Timeline:a.Timeline,PrevTimeline:a.PrevTimeline,NextOID:a.NextOID,Align:a.Align,Block:a.Block,Relseg:a.Relseg,WALBlock:a.WALBlock,WALSeg:a.WALSeg,Toast:a.Toast,Checksums:a.Checksums,CRC:a.CRC};if d!=want{t.Fatal(a.Stage,d,want)}}
 if len(m)!=4{t.Fatal(len(m))};t.Log("actual control files=4; independent throwaway cluster identities=2; initial/checkpoint, checksum on/off, 1/8 MiB WAL")
}
